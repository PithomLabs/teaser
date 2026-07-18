package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	mgo "github.com/mowshon/moviego/v2"
	xdraw "golang.org/x/image/draw"
)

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
	flag.Parse()

	// --- Step 1: Discover PNG files ---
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

	// --- Step 2: Sample at step interval ---
	var selected []string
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
	if *audioPath != "" {
		fmt.Printf("Audio:        %s\n", *audioPath)
		fmt.Printf("Volume:       %.0f%%\n", *audioVol*100)
		fmt.Printf("Audio fade:   %s\n", *audioFade)
	}
	fmt.Println()

	// --- Step 3: Resize images ---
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

	fmt.Printf("Resize:       %dx%d -> %dx%d\n", srcW, srcH, targetW, *targetHeight)
	fmt.Println()

	var resizedPaths []string
	for i, name := range selected {
		srcPath := filepath.Join(*srcDir, name)
		dstPath := filepath.Join(resizedDir, name)

		img := openAndDecode(srcPath)
		bounds := img.Bounds()
		w, h := bounds.Dx(), bounds.Dy()
		newW := w * *targetHeight / h

		// Use CatmullRom interpolation for sharp downscaling
		dst := image.NewRGBA(image.Rect(0, 0, newW, *targetHeight))
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, bounds, draw.Over, nil)

		// Pad narrower images to exact targetW so all frames share one size
		// (moviego transitions require identical clip dimensions)
		if newW < targetW {
			padded := image.NewRGBA(image.Rect(0, 0, targetW, *targetHeight))
			draw.Draw(padded, padded.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
			draw.Draw(padded, dst.Bounds(), dst, image.Point{}, draw.Src)
			dst = padded
			newW = targetW
		}

		// Write resized PNG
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

		fmt.Printf("  [%d/%d] %s -> %s (%dx%d)\n", i+1, len(selected), name, filepath.Base(dstPath), newW, *targetHeight)
	}

	// --- Step 4: Compute frame duration and rate ---
	numFrames := len(resizedPaths)
	fadeDur := *fade
	durNano := int64(*duration * float64(time.Second))

	var frameDur time.Duration
	var rateNum, rateDen int64

	if *crossfade && fadeDur > 0 {
		// With crossfade: total = (N * frameDur) - ((N-1) * fadeDur)
		// fps = numFrames / (targetDuration + (numFrames-1) * fadeDur)
		overlapTotal := time.Duration(numFrames-1) * fadeDur
		frameDurSec := (*duration*float64(time.Second) + float64(overlapTotal)) / float64(numFrames)
		frameDur = time.Duration(frameDurSec)
		overlapNano := int64(overlapTotal)
		rateNum = int64(numFrames) * int64(time.Second)
		rateDen = durNano + overlapNano
	} else {
		// Without crossfade: total = numFrames * frameDur
		// fps = numFrames / targetDuration
		frameDur = time.Duration(*duration * float64(time.Second) / float64(numFrames))
		rateNum = int64(numFrames) * int64(time.Second)
		rateDen = durNano
	}

	g := gcd(rateNum, rateDen)
	rateNum /= g
	rateDen /= g

	fmt.Printf("\nFrame dur:    %s (%.2f fps)\n", frameDur, float64(time.Second)/float64(frameDur))
	fmt.Printf("Rate:         %d/%d\n", rateNum, rateDen)
	if *crossfade && fadeDur > 0 {
		fmt.Printf("Overlap total: %s (%d transitions)\n", time.Duration(numFrames-1)*fadeDur, numFrames-1)
	}

	// --- Step 5: Build moviego sequence ---
	seq := mgo.NewSequence()

	for i, path := range resizedPaths {
		clip, err := mgo.Image(path)
		if err != nil {
			log.Fatalf("opening %s: %v", path, err)
		}
		clip = clip.WithDuration(frameDur)
		seq.Add(clip)

		// Add crossfade between this clip and the next (if enabled)
		if *crossfade && i < len(resizedPaths)-1 && fadeDur > 0 {
			seq.Then(mgo.Crossfade(fadeDur))
		}
	}

	final := seq.Video()
	if final.Err() != nil {
		log.Fatalf("building sequence: %v", final.Err())
	}

	// --- Step 5b: Attach audio (optional) ---
	targetDur := time.Duration(*duration * float64(time.Second))
	hasAudio := *audioPath != ""

	if hasAudio {
		audio, err := mgo.OpenAudio(*audioPath)
		if err != nil {
			log.Fatalf("opening audio: %v", err)
		}
		defer audio.Close()

		// Loop if shorter than video, truncate if longer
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

	// Verify output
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
