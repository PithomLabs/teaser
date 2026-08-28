package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func CheckTools() error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("ffmpeg not found in PATH: %w", err)
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return fmt.Errorf("ffprobe not found in PATH: %w", err)
	}
	return nil
}

func GetAudioDuration(audioPath string) (time.Duration, error) {
	cmd := exec.Command("ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		audioPath,
	)

	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe failed: %w", err)
	}

	trimmed := strings.TrimSpace(string(out))
	seconds, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, fmt.Errorf("cannot parse audio duration %q: %w", trimmed, err)
	}

	return time.Duration(seconds * float64(time.Second)), nil
}

func GenerateVideo(audioPath string, intervals []Interval, outputPath string) error {
	args := buildFFmpegArgs(audioPath, intervals, outputPath)

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg failed: %w", err)
	}

	return nil
}

func buildFFmpegArgs(audioPath string, intervals []Interval, outputPath string) []string {
	var args []string

	args = append(args, "-y")

	for _, iv := range intervals {
		durationSecs := iv.End.Seconds() - iv.Start.Seconds()
		args = append(args,
			"-loop", "1",
			"-t", fmt.Sprintf("%.3f", durationSecs),
			"-i", iv.Pic,
		)
	}

	args = append(args, "-i", audioPath)

	audioIdx := len(intervals)

	var filters []string
	for i := range intervals {
		filters = append(filters, fmt.Sprintf(
			"[%d:v]scale=1280:800:force_original_aspect_ratio=decrease,pad=1280:800:(ow-iw)/2:(oh-ih)/2:black,setsar=1,fps=30[v%d]",
			i, i,
		))
	}

	concatInputs := ""
	for i := range intervals {
		concatInputs += fmt.Sprintf("[v%d]", i)
	}

	filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=1:a=0[outv]", concatInputs, len(intervals)))

	args = append(args,
		"-filter_complex", strings.Join(filters, ";\n"),
		"-map", "[outv]",
		"-map", fmt.Sprintf("%d:a", audioIdx),
		"-c:v", "libx264",
		"-preset", "medium",
		"-crf", "23",
		"-c:a", "aac",
		"-b:a", "192k",
		"-movflags", "+faststart",
		outputPath,
	)

	return args
}
