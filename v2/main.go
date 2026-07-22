package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	mgo "github.com/mowshon/moviego/v2"
	xdraw "golang.org/x/image/draw"
)

// TimelineEntry represents a single image and its display duration.
type TimelineEntry struct {
	Image    string
	Duration time.Duration
}

func main() {
	srcDir := flag.String("src", "/home/chaschel/Documents/odyssey", "source directory containing PNG panels")
	step := flag.Int("step", 4, "sample increment (every Nth frame)")
	targetHeight := flag.Int("height", 1080, "target resize height (width auto-calculated)")
	duration := flag.Float64("duration", 15.0, "target video duration in seconds")
	fade := flag.Duration("fade", 100*time.Millisecond, "crossfade transition duration")
	outFile := flag.String("out", "teaser.mp4", "output filename")
	audioPath := flag.String("audio", "", "path to audio file (mp3, wav, etc.)")
	audioVol := flag.Float64("volume", 0.8, "audio volume (0.0-1.0)")
	audioFade := flag.Duration("audio-fade", 1*time.Second, "audio fade-in and fade-out duration")
	crossfade := flag.Bool("crossfade", true, "enable crossfade transitions between panels")
	timelinePath := flag.String("timeline", "", "path to timeline CSV (image,duration)")
	flag.Parse()

	// --- Step 1: Discover images ---
	var selected []string
	var clipDurations []time.Duration // non-nil in timeline mode
	isTimeline := *timelinePath != ""

	if isTimeline {
		timeline, err := parseTimeline(*timelinePath)
		if err != nil {
			log.Fatalf("parsing timeline: %v", err)
		}

		// Validate: all images exist in -src
		for _, entry := range timeline {
			if _, err := os.Stat(filepath.Join(*srcDir, entry.Image)); err != nil {
				log.Fatalf("timeline references missing file: %s", entry.Image)
			}
		}

		// Validate: crossfade does not exceed shortest clip
		if *crossfade && *fade > 0 {
			shortest := timeline[0].Duration
			for _, e := range timeline[1:] {
				if e.Duration < shortest {
					shortest = e.Duration
				}
			}
			if *fade >= shortest {
				log.Fatalf("crossfade (%s) cannot exceed shortest clip (%s)", *fade, shortest)
			}
		}

		for _, entry := range timeline {
			selected = append(selected, entry.Image)
			clipDurations = append(clipDurations, entry.Duration)
		}

		fmt.Printf("Source:       %s\n", *srcDir)
		fmt.Printf("Timeline:     %s (%d entries)\n", *timelinePath, len(selected))
		fmt.Printf("Target H:     %dpx\n", *targetHeight)
		fmt.Printf("Crossfade:    %v\n", *crossfade)
		if *crossfade {
			fmt.Printf("Fade:         %s\n", *fade)
		}
	} else {
		entries, err := os.ReadDir(*srcDir)
		if err != nil {
			log.Fatalf("reading source directory: %v", err)
		}

		var allPNGs []string
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".png") {
				allPNGs = append(allPNGs, e.Name())
			}
		}
		sort.Strings(allPNGs)

		if len(allPNGs) == 0 {
			log.Fatal("no PNG files found in source directory")
		}

		for i := 0; i < len(allPNGs); i += *step {
			selected = append(selected, allPNGs[i])
		}

		if len(selected) == 0 {
			log.Fatal("no frames selected — check -step value")
		}

		fmt.Printf("Source:       %s\n", *srcDir)
		fmt.Printf("Total PNGs:   %d\n", len(allPNGs))
		fmt.Printf("Selected:     %d frames (step=%d)\n", len(selected), *step)
		fmt.Printf("Target H:     %dpx\n", *targetHeight)
		fmt.Printf("Duration:     %.1fs\n", *duration)
		fmt.Printf("Crossfade:    %v\n", *crossfade)
		if *crossfade {
			fmt.Printf("Fade:         %s\n", *fade)
		}
	}

	if *audioPath != "" {
		fmt.Printf("Audio:        %s\n", *audioPath)
		fmt.Printf("Volume:       %.0f%%\n", *audioVol*100)
		fmt.Printf("Audio fade:   %s\n", *audioFade)
	}
	if isTimeline {
		fmt.Printf("warning:      -duration ignored because -timeline is provided\n")
	}
	fmt.Println()

	// --- Step 2: Resize images ---
	resizedDir := filepath.Join(".", "resized")
	if err := os.MkdirAll(resizedDir, 0o755); err != nil {
		log.Fatalf("creating resized directory: %v", err)
	}

	// Compute target width from first image's aspect ratio
	firstSrc := filepath.Join(*srcDir, selected[0])
	firstImg := openAndDecode(firstSrc)
	firstBounds := firstImg.Bounds()
	srcW := firstBounds.Dx()
	srcH := firstBounds.Dy()
	targetW := srcW * *targetHeight / srcH

	fmt.Printf("Resize:       all images -> %dx%d\n", targetW, *targetHeight)
	fmt.Println()

	var resizedPaths []string
	for i, name := range selected {
		srcPath := filepath.Join(*srcDir, name)
		dstPath := filepath.Join(resizedDir, name)

		img := openAndDecode(srcPath)
		bounds := img.Bounds()
		w, h := bounds.Dx(), bounds.Dy()

		// Scale to fit within target bounds
		scaleW := float64(targetW) / float64(w)
		scaleH := float64(*targetHeight) / float64(h)
		scale := scaleW
		if scaleH < scale {
			scale = scaleH
		}

		newW := int(float64(w) * scale)
		newH := int(float64(h) * scale)

		// Scale the image
		scaled := image.NewRGBA(image.Rect(0, 0, newW, newH))
		xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), img, bounds, draw.Over, nil)

		// Create target canvas with black background and center the image
		dst := image.NewRGBA(image.Rect(0, 0, targetW, *targetHeight))
		draw.Draw(dst, dst.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
		offX := (targetW - newW) / 2
		offY := (*targetHeight - newH) / 2
		draw.Draw(dst, image.Rect(offX, offY, offX+newW, offY+newH), scaled, image.Point{}, draw.Src)

		f, err := os.Create(dstPath)
		if err != nil {
			log.Fatalf("creating %s: %v", dstPath, err)
		}
		if err := png.Encode(f, dst); err != nil {
			f.Close()
			log.Fatalf("encoding %s: %v", dstPath, err)
		}
		f.Close()
		resizedPaths = append(resizedPaths, dstPath)

		fmt.Printf("  [%d/%d] %s -> %s (%dx%d)\n", i+1, len(selected), name, filepath.Base(dstPath), targetW, *targetHeight)
	}

	// --- Step 3: Compute frame duration and rate ---
	numFrames := len(resizedPaths)
	fadeDur := *fade

	var targetDur time.Duration
	var rateNum, rateDen int64

	if isTimeline {
		// Timeline mode: total = sum(durations) - (N-1)*crossfade
		var total time.Duration
		for _, d := range clipDurations {
			total += d
		}
		if *crossfade && fadeDur > 0 {
			total -= time.Duration(numFrames-1) * fadeDur
		}
		targetDur = total

		// Preserve existing rate computation: fps = numFrames / targetDur
		rateNum = int64(numFrames) * int64(time.Second)
		rateDen = int64(targetDur)
	} else {
		// Existing mode
		targetDur = time.Duration(*duration * float64(time.Second))
		durNano := int64(*duration * float64(time.Second))

		if *crossfade && fadeDur > 0 {
			overlapTotal := time.Duration(numFrames-1) * fadeDur
			overlapNano := int64(overlapTotal)
			rateNum = int64(numFrames) * int64(time.Second)
			rateDen = durNano + overlapNano
		} else {
			rateNum = int64(numFrames) * int64(time.Second)
			rateDen = durNano
		}
	}

	gcdVal := gcd(rateNum, rateDen)
	rateNum /= gcdVal
	rateDen /= gcdVal

	fps := float64(time.Second) / (float64(targetDur+time.Duration(numFrames-1)*fadeDur) / float64(numFrames))

	fmt.Printf("\nTarget dur:   %s (%.2f fps)\n", targetDur, fps)
	fmt.Printf("Rate:         %d/%d\n", rateNum, rateDen)
	if *crossfade && fadeDur > 0 {
		fmt.Printf("Overlap total: %s (%d transitions)\n", time.Duration(numFrames-1)*fadeDur, numFrames-1)
	}

	// --- Step 4: Build moviego sequence ---
	seq := mgo.NewSequence()

	for i, path := range resizedPaths {
		clip, err := mgo.Image(path)
		if err != nil {
			log.Fatalf("opening %s: %v", path, err)
		}

		// Set clip duration: per-clip from timeline, or uniform
		var clipDur time.Duration
		if isTimeline {
			clipDur = clipDurations[i]
		} else {
			if *crossfade && fadeDur > 0 {
				overlapTotal := time.Duration(numFrames-1) * fadeDur
				clipDur = time.Duration((float64(targetDur) + float64(overlapTotal)) / float64(numFrames))
			} else {
				clipDur = time.Duration(float64(targetDur) / float64(numFrames))
			}
		}
		clip = clip.WithDuration(clipDur)

		// Fade in on first clip, fade out on last clip
		if i == 0 && fadeDur > 0 {
			clip = clip.FadeIn(fadeDur)
		}
		if i == numFrames-1 && fadeDur > 0 {
			clip = clip.FadeOut(fadeDur)
		}

		seq.Add(clip)

		if *crossfade && i < numFrames-1 && fadeDur > 0 {
			seq.Then(mgo.Crossfade(fadeDur))
		}
	}

	final := seq.Video()
	if final.Err() != nil {
		log.Fatalf("building sequence: %v", final.Err())
	}

	// --- Step 5: Attach audio (optional) ---
	hasAudio := *audioPath != ""

	if hasAudio {
		audio, err := mgo.OpenAudio(*audioPath)
		if err != nil {
			log.Fatalf("opening audio: %v", err)
		}
		defer audio.Close()

		audioDur := audio.Duration()
		bed := audio
		if audioDur < targetDur {
			loops := int(math.Ceil(float64(targetDur) / float64(audioDur)))
			bed = bed.Loop(loops)
		}
		bed = bed.Subclip(0, targetDur)
		bed = bed.Volume(*audioVol)
		if *audioFade > 0 {
			bed = bed.FadeIn(*audioFade).FadeOut(*audioFade)
		}

		final = final.WithAudio(bed)
		fmt.Printf("Audio:        attached (%s, %.0f%% volume)\n", *audioPath, *audioVol*100)
	}

	// --- Step 6: Write output video ---
	outPath := filepath.Join(".", *outFile)
	fmt.Printf("\nEncoding:     %s\n", outPath)

	ctx := context.Background()
	if err := mgo.WriteVideo(ctx, final, outPath, mgo.ExportOptions{
		Rate:            mgo.Rate{Num: int(rateNum), Den: int(rateDen)},
		Codec:           "libx264",
		CRF:             20,
		ExtraOutputArgs: []string{"-movflags", "+faststart"},
		DisableAudio:    !hasAudio,
	}); err != nil {
		log.Fatalf("writing video: %v", err)
	}

	info, err := os.Stat(outPath)
	if err != nil {
		log.Fatalf("stat output: %v", err)
	}

	fmt.Printf("Done!         %s (%.1f MB)\n", outPath, float64(info.Size())/(1024*1024))
	fmt.Printf("Resized dir:  %s (preserved)\n", resizedDir)
}

// openAndDecode opens a PNG file and decodes it into an image.Image.
// Fatals on error since all inputs are validated PNGs.
func openAndDecode(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalf("opening %s: %v", path, err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		log.Fatalf("decoding %s: %v", path, err)
	}

	return img
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func parseTimeline(path string) ([]TimelineEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening timeline: %w", err)
	}
	defer f.Close()

	// Strip comment lines and blank lines before CSV parsing
	var filtered []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		filtered = append(filtered, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading timeline: %w", err)
	}

	if len(filtered) == 0 {
		return nil, fmt.Errorf("timeline contains no entries")
	}

	// Reconstruct as CSV from filtered lines
	csvStr := strings.Join(filtered, "\n")
	reader := csv.NewReader(strings.NewReader(csvStr))

	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("invalid timeline format, expected: image,duration")
	}
	if len(header) != 2 || strings.TrimSpace(header[0]) != "image" || strings.TrimSpace(header[1]) != "duration" {
		return nil, fmt.Errorf("invalid timeline format, expected: image,duration")
	}

	var entries []TimelineEntry
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("invalid timeline format, expected: image,duration")
		}
		if len(row) != 2 {
			return nil, fmt.Errorf("invalid timeline format, expected: image,duration")
		}

		image := strings.TrimSpace(row[0])
		durStr := strings.TrimSpace(row[1])

		secs, err := strconv.ParseFloat(durStr, 64)
		if err != nil || secs <= 0 {
			return nil, fmt.Errorf("invalid duration for: %s", image)
		}

		entries = append(entries, TimelineEntry{
			Image:    image,
			Duration: time.Duration(secs * float64(time.Second)),
		})
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("timeline contains no entries")
	}

	return entries, nil
}
