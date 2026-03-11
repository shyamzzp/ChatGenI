package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/shyamzzp/chatgeni/internal/chat"
	"github.com/shyamzzp/chatgeni/internal/render"
	"github.com/shyamzzp/chatgeni/internal/video"
)

func main() {
	inputPath := flag.String("input", "", "Path to the input chat JSON file")
	outputPath := flag.String("output", "output/chat.mp4", "Path to the generated MP4")
	workdir := flag.String("workdir", "", "Directory to store rendered frames (defaults to a temp dir)")
	keepFrames := flag.Bool("keep-frames", false, "Keep rendered PNG frames after export")
	flag.Parse()

	if *inputPath == "" {
		exitf("missing required -input flag")
	}

	spec, err := chat.LoadFromFile(*inputPath)
	if err != nil {
		exitf("load chat: %v", err)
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

	if err := video.ExportMP4(framesDir, *outputPath, spec.Video.FPS); err != nil {
		exitf("export mp4: %v", err)
	}

	fmt.Printf("video written to %s\n", *outputPath)
	if *keepFrames {
		fmt.Printf("frames kept in %s\n", framesDir)
	}
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
