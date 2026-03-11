package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/shyamzzp/chatgeni/internal/bridge"
	"github.com/shyamzzp/chatgeni/internal/chat"
	"github.com/shyamzzp/chatgeni/internal/render"
	"github.com/shyamzzp/chatgeni/internal/video"
)

type avatarFlag struct {
	values map[string]string
}

func (a *avatarFlag) String() string {
	if len(a.values) == 0 {
		return ""
	}
	parts := make([]string, 0, len(a.values))
	for id, path := range a.values {
		parts = append(parts, id+"="+path)
	}
	return strings.Join(parts, ",")
}

func (a *avatarFlag) Set(value string) error {
	parts := strings.SplitN(value, "=", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return fmt.Errorf("avatar flag must be id=path, got %q", value)
	}
	if a.values == nil {
		a.values = map[string]string{}
	}
	a.values[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	return nil
}

func main() {
	listenAddr := flag.String("listen", "", "Start the HTTP render bridge on this address instead of running a single export")
	inputPath := flag.String("input", "", "Path to the input chat JSON file")
	outputPath := flag.String("output", "output/chat.mp4", "Path to the generated MP4")
	workdir := flag.String("workdir", "", "Directory to store rendered frames (defaults to a temp dir)")
	keepFrames := flag.Bool("keep-frames", false, "Keep rendered PNG frames after export")
	width := flag.Int("width", 0, "Override video width")
	height := flag.Int("height", 0, "Override video height")
	fps := flag.Int("fps", 0, "Override video fps")
	typingMS := flag.Int("typing-ms", 0, "Override default typing duration in ms")
	messageHoldMS := flag.Int("message-hold-ms", 0, "Override default message hold duration in ms")
	endingHoldMS := flag.Int("ending-hold-ms", 0, "Override ending hold duration in ms")
	bgImage := flag.String("bg-image", "", "Override chat background image path")
	bgColor := flag.String("bg-color", "", "Override chat background fallback color")
	bgOverlay := flag.Float64("bg-overlay", -1, "Background overlay opacity from 0 to 1")
	audioPath := flag.String("audio", "", "Optional music/audio file to mux into the MP4")
	audioVolume := flag.Float64("audio-volume", -1, "Audio volume multiplier from 0 to 2")
	audioLoop := flag.Bool("audio-loop", false, "Loop audio to match the video duration")
	mute := flag.Bool("mute", false, "Disable audio even if configured in JSON")
	headerSubtitle := flag.String("subtitle", "", "Override the header subtitle text")
	composerPlaceholder := flag.String("composer-placeholder", "", "Override the composer placeholder text")
	var avatars avatarFlag
	flag.Var(&avatars, "avatar", "Set participant avatar image as id=path. Repeatable.")
	flag.Parse()

	if *listenAddr != "" {
		fmt.Printf("chatgeni render bridge listening on %s\n", *listenAddr)
		if err := bridge.ListenAndServe(*listenAddr); err != nil {
			exitf("start render bridge: %v", err)
		}
		return
	}

	if *inputPath == "" {
		exitf("missing required -input flag")
	}

	spec, err := chat.LoadFromFile(*inputPath)
	if err != nil {
		exitf("load chat: %v", err)
	}

	overrides := chat.Overrides{
		Width:               *width,
		Height:              *height,
		FPS:                 *fps,
		TypingMS:            *typingMS,
		MessageHoldMS:       *messageHoldMS,
		EndingHoldMS:        *endingHoldMS,
		BackgroundImage:     *bgImage,
		BackgroundColor:     *bgColor,
		BackgroundOverlay:   *bgOverlay,
		AudioPath:           *audioPath,
		AudioVolume:         *audioVolume,
		AudioLoop:           *audioLoop,
		HeaderSubtitle:      *headerSubtitle,
		ComposerPlaceholder: *composerPlaceholder,
		Avatars:             avatars.values,
	}
	if err := spec.ApplyOverrides(overrides); err != nil {
		exitf("apply overrides: %v", err)
	}
	if *mute {
		spec.Audio.Path = ""
	}

	framesDir := *workdir
	if framesDir == "" {
		framesDir, err = os.MkdirTemp("", "chatgeni-frames-*")
		if err != nil {
			exitf("create temp dir: %v", err)
		}
		if !*keepFrames {
			defer os.RemoveAll(framesDir)
		}
	} else {
		if err := os.MkdirAll(framesDir, 0o755); err != nil {
			exitf("create workdir: %v", err)
		}
	}

	renderer, err := render.New(spec)
	if err != nil {
		exitf("create renderer: %v", err)
	}

	if err := renderer.RenderFrames(framesDir); err != nil {
		exitf("render frames: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(*outputPath), 0o755); err != nil {
		exitf("prepare output dir: %v", err)
	}

	exportOptions := video.ExportOptions{
		FPS:         spec.Video.FPS,
		AudioPath:   spec.Audio.Path,
		AudioVolume: spec.Audio.Volume,
		AudioLoop:   spec.Audio.Loop,
	}
	if err := video.ExportMP4(framesDir, *outputPath, exportOptions); err != nil {
		exitf("export mp4: %v", err)
	}

	fmt.Printf("video written to %s\n", *outputPath)
	if spec.Audio.Path != "" {
		fmt.Printf("audio muxed from %s\n", spec.Audio.Path)
	}
	if *keepFrames {
		fmt.Printf("frames kept in %s\n", framesDir)
	}
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
