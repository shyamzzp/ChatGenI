package bridge

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/shyamzzp/chatgeni/internal/chat"
	"github.com/shyamzzp/chatgeni/internal/render"
	"github.com/shyamzzp/chatgeni/internal/video"
)

const maxRenderBodyBytes = 64 << 20

func ListenAndServe(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/render", handleRender)

	return http.ListenAndServe(addr, withCORS(mux))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleRender(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	defer r.Body.Close()
	bodyReader := http.MaxBytesReader(w, r.Body, maxRenderBodyBytes)
	body, err := io.ReadAll(bodyReader)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("read request body: %v", err))
		return
	}

	workspaceDir, err := os.MkdirTemp("", "chatgeni-render-*")
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Sprintf("create temp workspace: %v", err))
		return
	}
	defer os.RemoveAll(workspaceDir)

	spec, err := prepareSpec(body, workspaceDir)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	framesDir := filepath.Join(workspaceDir, "frames")
	if err := os.MkdirAll(framesDir, 0o755); err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Sprintf("create frames dir: %v", err))
		return
	}

	renderer, err := render.New(spec)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("create renderer: %v", err))
		return
	}
	if err := renderer.RenderFrames(framesDir); err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Sprintf("render frames: %v", err))
		return
	}

	outputPath := filepath.Join(workspaceDir, "chatgeni.mp4")
	exportOptions := video.ExportOptions{
		FPS:         spec.Video.FPS,
		AudioPath:   spec.Audio.Path,
		AudioVolume: spec.Audio.Volume,
		AudioLoop:   spec.Audio.Loop,
	}
	if err := video.ExportMP4(framesDir, outputPath, exportOptions); err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Sprintf("export mp4: %v", err))
		return
	}

	filename := safeFilename(spec.ChatTitle)
	if filename == "" {
		filename = "chatgeni-export"
	}

	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename+".mp4"))
	http.ServeFile(w, r, outputPath)
}

func prepareSpec(body []byte, workspaceDir string) (*chat.Spec, error) {
	var spec chat.Spec
	if err := json.Unmarshal(body, &spec); err != nil {
		return nil, fmt.Errorf("decode render request: %w", err)
	}

	assetsDir := filepath.Join(workspaceDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return nil, fmt.Errorf("create assets dir: %w", err)
	}

	backgroundImage, err := materializeAsset(spec.Background.Image, assetsDir, "background")
	if err != nil {
		return nil, fmt.Errorf("background image: %w", err)
	}
	spec.Background.Image = backgroundImage

	audioPath, err := materializeAsset(spec.Audio.Path, assetsDir, "audio")
	if err != nil {
		return nil, fmt.Errorf("audio: %w", err)
	}
	spec.Audio.Path = audioPath

	for i := range spec.Participants {
		avatarPath, err := materializeAsset(spec.Participants[i].AvatarImage, assetsDir, spec.Participants[i].ID+"-avatar")
		if err != nil {
			return nil, fmt.Errorf("avatar for %s: %w", spec.Participants[i].ID, err)
		}
		spec.Participants[i].AvatarImage = avatarPath
	}

	if err := spec.Normalize(); err != nil {
		return nil, err
	}

	return &spec, nil
}

func materializeAsset(value, assetsDir, name string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || !strings.HasPrefix(value, "data:") {
		return value, nil
	}

	mediaType, payload, err := splitDataURI(value)
	if err != nil {
		return "", err
	}

	decoded, err := decodeDataPayload(payload)
	if err != nil {
		return "", err
	}

	ext := assetExtension(mediaType)
	fileName := safeFilename(name)
	if fileName == "" {
		fileName = "asset"
	}
	path := filepath.Join(assetsDir, fileName+ext)
	if err := os.WriteFile(path, decoded, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func splitDataURI(value string) (string, string, error) {
	parts := strings.SplitN(value, ",", 2)
	if len(parts) != 2 {
		return "", "", errors.New("invalid data URI")
	}

	header := strings.TrimPrefix(parts[0], "data:")
	mediaType := "application/octet-stream"
	if header != "" {
		segments := strings.Split(header, ";")
		if segments[0] != "" {
			mediaType = segments[0]
		}
	}

	return mediaType, parts[1], nil
}

func decodeDataPayload(value string) ([]byte, error) {
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err == nil {
		return decoded, nil
	}

	escaped, unescapeErr := url.PathUnescape(value)
	if unescapeErr != nil {
		return nil, fmt.Errorf("decode data URI: %w", err)
	}
	return []byte(escaped), nil
}

func assetExtension(mediaType string) string {
	if mediaType == "" {
		return ".bin"
	}

	if mediaType == "audio/mp4" {
		return ".m4a"
	}

	extensions, err := mime.ExtensionsByType(mediaType)
	if err == nil && len(extensions) > 0 {
		return extensions[0]
	}
	return ".bin"
}

func safeFilename(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "-")

	var builder strings.Builder
	lastDash := false
	for _, r := range value {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlphaNum {
			builder.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			builder.WriteByte('-')
			lastDash = true
		}
	}

	return strings.Trim(builder.String(), "-")
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]string{"error": message})
}
