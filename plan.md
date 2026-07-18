# Graphic Novel Teaser Video Generator

A general-purpose Go program that samples sequentially numbered PNG panels at a configurable step interval, resizes them to a target height, and stitches them into a crossfaded teaser video using [moviego](https://github.com/mowshon/moviego).

## Files

| File | Purpose |
|---|---|
| `main.go` | The Go program |
| `go.mod` | Go module definition (auto-generated) |

## Command-line Flags

| Flag | Default | Description |
|---|---|---|
| `-src` | `/home/chaschel/Documents/odyssey` | Source directory containing PNG panels |
| `-step` | `4` | Sample increment (every Nth frame) |
| `-height` | `1080` | Target resize height (width calculated to preserve aspect ratio) |
| `-duration` | `15.0` | Target video duration in seconds |
| `-fade` | `100ms` | Crossfade transition duration between panels |
| `-out` | `teaser.mp4` | Output filename (written in the program's directory) |

## Algorithm

### Step 1: Generate frame list

```
for i := 0; i < totalPNGs; i += step {
    filenames = append(filenames, fmt.Sprintf("%03d.png", i))
}
```

With step=4 on 228 files: produces 57 filenames (`000.png` through `224.png`).

### Step 2: Resize images (Go stdlib)

For each source PNG:

1. `os.Open` + `png.Decode` to load the image
2. Compute new width: `newW = srcW * targetH / srcH`
   - Source 1536x1024 with targetH=1080 yields **1620x1080** (exact integer)
3. Create destination `*image.RGBA` at target dimensions
4. Scale using `draw.ApproxBiLinear.Scale()` from `golang.org/x/image/draw` for quality bilinear resampling
5. Encode to `resized/NNN.png` with `png.Encode`

This avoids loading all originals into the video renderer memory.

### Step 3: Compute frame duration for transitions

With `N` frames and crossfade duration `t`, the per-frame duration must be:

```
frameDur = (targetDuration + (N-1) * t) / N
```

This accounts for the overlap: each crossfade eats `t` seconds from the total timeline.

Example: N=57, t=0.1s, dur=15.0s

```
frameDur = (15.0 + 56 * 0.1) / 57 = 20.6 / 57 = 0.3614s (~2.77 fps)
```

### Step 4: Build transition sequence (moviego)

```go
seq := mgo.NewSequence()
for i, path := range resizedPaths {
    clip, _ := mgo.Image(path)
    clip = clip.WithDuration(frameDur)
    seq.Add(clip)
    if i < len(resizedPaths)-1 {
        seq.Then(mgo.Crossfade(fadeDur))
    }
}
final := seq.Video()
```

### Step 5: Write video

```go
mgo.WriteVideo(ctx, final, outputPath, mgo.ExportOptions{
    Codec: "libx264",
    CRF:   20,
})
```

No explicit `Rate` needed -- the Sequence derives its rate from the frame durations.

### Step 6: Cleanup

Leave `resized/` directory on disk for inspection.

## Dependencies

| Dependency | Install | Purpose |
|---|---|---|
| `ffmpeg` | `sudo apt-get install -y ffmpeg` | MovieGo shells out to ffmpeg for encoding |
| `github.com/mowshon/moviego/v2` | `go get` | Video stitching, transitions, crossfades |
| `golang.org/x/image` | Transitive via moviego | `draw.ApproxBiLinear` for quality resize |

## Build and Run

```bash
sudo apt-get install -y ffmpeg
mkdir -p /home/chaschel/Documents/go/teaser
cd /home/chaschel/Documents/go/teaser
go mod init teaser
go get github.com/mowshon/moviego/v2@latest
go run main.go -src /home/chaschel/Documents/odyssey -step 4
```

## Output

`/home/chaschel/Documents/go/teaser/teaser.mp4`

- Duration: 15.0 seconds
- Frames: 57 panels (every 4th from 000-227)
- Transitions: 56 crossfades at 100ms each
- Resolution: 1620x1080
- Codec: H.264 (libx264), CRF 20

## Key Design Decisions

1. **Pure Go resize** -- no Python/Pillow. Uses `golang.org/x/image/draw.ApproxBiLinear` for quality downscaling.
2. **Crossfade transitions** -- `mgo.NewSequence().Add().Then(mgo.Crossfade()).Video()` is the idiomatic moviego pattern. Each transition overlaps adjacent frames by the specified duration.
3. **Rational frame duration** -- computed as `(dur + (N-1)*fade) / N` to exactly hit the target duration after accounting for transition overlaps.
4. **CLI flags** -- makes the script reusable for any folder of numbered PNGs with any step/height/duration.
5. **`resized/` preserved** -- left on disk for inspection as requested.
