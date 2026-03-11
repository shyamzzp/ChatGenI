package video

import (
	"fmt"
	"os"
	"os/exec"
)

type ExportOptions struct {
	FPS         int
	AudioPath   string
	AudioVolume float64
	AudioLoop   bool
}

func ExportMP4(framesDir, outputPath string, options ExportOptions) error {
	args := []string{
		"-y",
		"-framerate", fmt.Sprintf("%d", options.FPS),
		"-i", framesDir + "/frame_%05d.png",
	}

	if options.AudioPath != "" {
		if _, err := os.Stat(options.AudioPath); err != nil {
			return fmt.Errorf("audio file %q: %w", options.AudioPath, err)
		}
		if options.AudioLoop {
			args = append(args, "-stream_loop", "-1")
		}
		args = append(args, "-i", options.AudioPath)
		args = append(args,
			"-filter:a", fmt.Sprintf("volume=%.2f", options.AudioVolume),
			"-c:a", "aac",
			"-b:a", "192k",
			"-shortest",
		)
	}

	args = append(args,
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-preset", "medium",
		"-movflags", "+faststart",
		outputPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg failed: %w: %s", err, string(output))
	}
	return nil
}
