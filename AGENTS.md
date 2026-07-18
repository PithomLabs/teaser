# AGENTS.md

## Build

```bash
go build -o teaser .
```

## Run

```bash
# Silent teaser
./teaser -src /path/to/pngs -step 4

# With audio
./teaser -src /path/to/pngs -step 4 -audio soundtrack.mp3 -volume 0.8 -audio-fade 2s
```

## Dependencies

- `github.com/mowshon/moviego/v2` — video encoding via ffmpeg
- `golang.org/x/image/draw` — bilinear image resizing
- System: `ffmpeg`, `ffprobe`

## Architecture

Single-file Go program (`main.go`, ~240 lines).

### Pipeline

1. **Discover** — scans `-src` for `.png` files, sorts alphabetically
2. **Sample** — selects every `-step`-th file
3. **Resize** — bilinear downscale to `-height`, pad narrower images to uniform width (moviego requires identical clip dimensions for transitions)
4. **Sequence** — builds `mgo.NewSequence()` with `mgo.Crossfade(-fade)` between each clip
5. **Audio** — if `-audio` provided: open, loop if shorter than video, truncate if longer, apply volume and fades, attach with `.WithAudio()`
6. **Encode** — `mgo.WriteVideo()` with H.264, CRF 20, `-movflags +faststart`

### Key constraints

- MovieGo transitions enforce `a.Size() == b.Size()` — all resized images must be pixel-identical dimensions. The padding step (`main.go:98-106`) handles this.
- MovieGo requires an explicit `Rate` for generated graphs (images have no inherent fps). Computed as rational `Rate{Num, Den}` via GCD reduction (`main.go:134-145`).
- Frame duration formula: `frameDur = (targetDur + (N-1)*fadeDur) / N` to account for crossfade overlaps.
- Audio: looped if shorter than video (`.Loop(n)`), truncated if longer (`.Subclip(0, dur)`). `DisableAudio` export flag is conditional on `-audio` being empty.

### File layout

```
teaser/
├── main.go        # all logic
├── go.mod
├── go.sum
├── resized/       # temp dir with resized PNGs (preserved)
├── teaser.mp4     # output
├── README.md
├── AGENTS.md
├── plan.md        # original plan
└── plan2.md       # revised plan (transition size fix)
```
