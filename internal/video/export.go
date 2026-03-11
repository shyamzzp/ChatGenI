package video

import (
	"fmt"
	"os/exec"
)

func ExportMP4(framesDir, outputPath string, fps int) error {
	cmd := exec.Command(
		"ffmpeg",
		"-y",
		"-framerate", fmt.Sprintf("%d", fps),
		"-i", framesDir+"/frame_%05d.png",
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-preset", "medium",
		"-movflags", "+faststart",
		outputPath,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg failed: %w: %s", err, string(output))
	}
	return nil
}
