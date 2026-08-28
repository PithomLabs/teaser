package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	audioPath := flag.String("audio", "audio.mp3", "path to input audio file")
	timelinePath := flag.String("timeline", "timeline.csv", "path to timeline CSV file")
	outputPath := flag.String("output", "output.mp4", "path to output video file")
	flag.Parse()

	if err := run(*audioPath, *timelinePath, *outputPath); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("done — wrote %s\n", *outputPath)
}

func run(audioPath, timelinePath, outputPath string) error {
	if err := CheckTools(); err != nil {
		return err
	}

	if _, err := os.Stat(audioPath); os.IsNotExist(err) {
		return fmt.Errorf("audio file not found: %s", audioPath)
	}

	if _, err := os.Stat(timelinePath); os.IsNotExist(err) {
		return fmt.Errorf("timeline file not found: %s", timelinePath)
	}

	entries, err := ParseCSV(timelinePath)
	if err != nil {
		return err
	}

	for _, e := range entries {
		if _, err := os.Stat(e.Pic); os.IsNotExist(err) {
			return fmt.Errorf("image file not found: %s", e.Pic)
		}
	}

	audioDuration, err := GetAudioDuration(audioPath)
	if err != nil {
		return err
	}

	intervals, err := ComputeIntervals(entries, audioDuration)
	if err != nil {
		return err
	}

	fmt.Printf("audio duration: %s\n", FormatDuration(audioDuration))
	fmt.Printf("images: %d\n", len(intervals))
	for _, iv := range intervals {
		fmt.Printf("  %s  %s–%s\n", iv.Pic, FormatDuration(iv.Start), FormatDuration(iv.End))
	}

	if err := GenerateVideo(audioPath, intervals, outputPath); err != nil {
		return err
	}

	return nil
}
