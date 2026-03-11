package bridge

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareSpecMaterializesDataAssets(t *testing.T) {
	t.Parallel()

	workspaceDir := t.TempDir()
	imageData := base64.StdEncoding.EncodeToString([]byte("png-bytes"))

	spec, err := prepareSpec([]byte(`{
		"chat_title": "Bridge Render",
		"theme": "whatsapp",
		"background": {
			"color": "#efe8df",
			"image": "data:image/png;base64,`+imageData+`",
			"overlay_opacity": 0.18
		},
		"audio": {
			"path": "",
			"volume": 0.85,
			"loop": false
		},
		"ui": {
			"header_subtitle": "online",
			"composer_placeholder": "Message"
		},
		"participants": [
			{
				"id": "ava",
				"display_name": "Ava",
				"side": "left",
				"avatar_color": "#7bc3a3",
				"avatar_image": "data:image/png;base64,`+imageData+`"
			},
			{
				"id": "noah",
				"display_name": "Noah",
				"side": "right",
				"avatar_color": "#f4b183",
				"avatar_image": ""
			}
		],
		"messages": [
			{
				"sender": "ava",
				"text": "hello",
				"timestamp": "10:12 AM",
				"show_typing": false
			}
		],
		"video": {
			"width": 1080,
			"height": 1920,
			"fps": 30,
			"typing_ms": 900,
			"message_hold_ms": 1600,
			"ending_hold_ms": 2200
		}
	}`), workspaceDir)
	if err != nil {
		t.Fatalf("prepareSpec returned error: %v", err)
	}

	if spec.Background.Image == "" || spec.Background.Image[:5] == "data:" {
		t.Fatalf("expected background image to be materialized, got %q", spec.Background.Image)
	}
	if spec.Participants[0].AvatarImage == "" || spec.Participants[0].AvatarImage[:5] == "data:" {
		t.Fatalf("expected avatar image to be materialized, got %q", spec.Participants[0].AvatarImage)
	}

	for _, assetPath := range []string{spec.Background.Image, spec.Participants[0].AvatarImage} {
		if _, err := os.Stat(assetPath); err != nil {
			t.Fatalf("expected asset %q to exist: %v", assetPath, err)
		}
		if filepath.Dir(assetPath) == workspaceDir {
			t.Fatalf("expected asset %q inside assets dir", assetPath)
		}
	}
}

func TestSafeFilename(t *testing.T) {
	t.Parallel()

	if got := safeFilename(" Weekend Plan!! "); got != "weekend-plan" {
		t.Fatalf("expected sanitized filename, got %q", got)
	}
	if got := safeFilename("###"); got != "" {
		t.Fatalf("expected empty filename for punctuation-only input, got %q", got)
	}
}
