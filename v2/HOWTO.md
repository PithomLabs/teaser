# Teaser — HOWTO

Builds a crossfaded MP4 video from PNG images. Two modes: simple (uniform duration) and timeline (per-image duration control).

## Requirements

- Go 1.25+
- ffmpeg (`sudo apt-get install -y ffmpeg`)

```bash
go mod init teaser
go get github.com/mowshon/moviego/v2@latest
go build -o teaser .
```

---

## Quick Start (Simple Mode)

Every image gets the same duration. Images are discovered automatically from `-src`, sorted alphabetically, and sampled at `-step` intervals.

```bash
# 15-second silent teaser, every 4th image
./teaser -src /path/to/pngs -step 4

# 10-second teaser at 720p
./teaser -src /path/to/pngs -step 2 -height 720 -duration 10

# With background music
./teaser -src /path/to/pngs -step 4 -audio soundtrack.mp3

# Dramatic soundtrack, lower volume
./teaser -src /path/to/pngs -step 4 -audio score.mp3 -volume 0.6 -audio-fade 2s

# Disable crossfades
./teaser -src /path/to/pngs -step 4 -crossfade=false
```

Produces `teaser.mp4` and a `resized/` directory with the processed frames.

---

## Timeline Mode

Timeline mode gives you **per-image duration control**. Instead of every image lasting the same amount of time, you define exactly how long each image stays on screen.

This is the mode you want when:

- Different images need different amounts of screen time
- You are narrating over the video and need images to **hold** while you talk
- You want fast transitions between some images and long holds on others

### How it works

1. Create a CSV file listing each image and its duration
2. Run teaser with `-timeline your-file.csv`
3. teaser builds the video with your exact timing

```bash
./teaser \
    -src /path/to/pngs \
    -timeline presentation.csv \
    -audio narration.wav \
    -out demo.mp4
```

In timeline mode:

- `-duration` is **ignored** (the CSV controls timing)
- `-step` is **ignored** (the CSV controls which images and their order)
- `-src` is still used as the base directory for image paths
- `-fade`, `-audio`, `-volume`, `-audio-fade` still work

---

## Creating a Timeline CSV

### Format

```csv
image,duration
cover.png,6
workflow.png,15
github.png,8
ending.png,5
```

### Rules

| Rule | Detail |
|---|---|
| Header row | First line must be `image,duration` |
| Image path | Filename relative to `-src`, not an absolute path |
| Duration | Seconds, integer or float (e.g. `3` or `2.5`) |
| Duration | Must be greater than 0 |
| Order | Preserved exactly — no sorting, no inference |
| Duplicates | Allowed — the same image can appear multiple times |
| Comments | Lines starting with `#` are ignored |
| Blank lines | Ignored |

### Full example

```csv
# OpenAI Build Week Demo

cover.png,6

# The Problem — narrator explains the challenge
problem.png,12

# Quick montage of existing tools
tool1.png,3
tool2.png,3
tool3.png,3

# Our Solution — key moment, extended hold
solution.png,15

# Demo walkthrough
demo1.png,4
demo2.png,4
demo3.png,4

# Results
results.png,8

# Ending
ending.png,5
```

---

## Holding on Specific Images

To **hold** on a specific image — keeping it on screen longer while you narrate — assign it a larger duration in the timeline CSV.

```csv
# Fast transition (2 seconds)
intro.png,2

# Hold here — narrator explains the core idea (15 seconds)
key-insight.png,15

# Back to fast transitions
detail1.png,2
detail2.png,2
```

The duration value **is** the hold time. There is no separate "pause" command. If you want an image to stay on screen for 20 seconds while you talk about it, write `20` in the duration column.

**Practical guidance:**

| Duration | Effect |
|---|---|
| 2–3s | Quick flash, montage pacing |
| 5–8s | Comfortable glance |
| 10–12s | Narrator explains something |
| 15–20s | Deep dive, key moment |
| 25s+ | Extended hold for long narration |

---

## All Flags

| Flag | Default | Description |
|---|---|---|
| `-src` | `/home/chaschel/Documents/odyssey` | Directory containing PNG panels |
| `-step` | `4` | Sample every Nth frame (simple mode only) |
| `-height` | `1080` | Target height (width auto-calculated) |
| `-duration` | `15.0` | Target video duration in seconds (simple mode only) |
| `-fade` | `100ms` | Crossfade transition duration between panels |
| `-crossfade` | `true` | Enable crossfade transitions |
| `-out` | `teaser.mp4` | Output filename |
| `-audio` | `""` | Path to audio file (mp3, wav, etc.) |
| `-volume` | `0.8` | Audio volume (0.0–1.0) |
| `-audio-fade` | `1s` | Audio fade-in and fade-out duration |
| `-timeline` | `""` | Path to timeline CSV (enables timeline mode) |

---

## Audio

Attach any audio file. If the audio is shorter than the video, it loops. If longer, it is truncated.

```bash
# Background music at 80% volume
./teaser -src panels -step 4 -audio music.mp3 -volume 0.8

# Narration with gentle fade in/out
./teaser -src panels -step 4 -audio narration.wav -audio-fade 2s

# Timeline mode with narration
./teaser -src panels -timeline presentation.csv -audio narration.wav
```

In timeline mode, the video duration is determined by the CSV. Audio plays from the beginning and is trimmed to match.

---

## Crossfades

Crossfades blend one image into the next. Enabled by default.

```bash
# Default: 100ms crossfade
./teaser -src panels -step 4

# Slower, more dramatic crossfade
./teaser -src panels -step 4 -fade 500ms

# No crossfades
./teaser -src panels -step 4 -crossfade=false
```

In timeline mode, crossfade duration must be **shorter than the shortest clip** in the CSV. If it is not, teaser exits with an error.

---

## Fade In / Out

Teaser automatically applies:

- **Fade in** on the first image (uses the `-fade` duration)
- **Fade out** on the last image (uses the `-fade` duration)

No configuration needed. To disable, set `-crossfade=false`.

---

## Sample `timeline.csv`

A complete 57-image timeline using every frame from the `resized/` directory. Demonstrates varying durations, hold scenes, fast montages, and comments.

```csv
# =============================================================
# Sample Timeline — 57 images from The Odyssey Illustrated
# =============================================================
# This file demonstrates all timeline features:
#   - Varying durations (2s to 15s)
#   - Hold scenes for narration
#   - Fast montage sections
#   - Comments and blank lines
#   - Full use of all 57 resized frames
# =============================================================

# --- Opening: brief intro ---
000.png,3
004.png,3
008.png,3
012.png,3

# --- Hold: narrator introduces the story ---
016.png,10

# --- Montage: fast sequence ---
020.png,2
024.png,2
028.png,2

# --- Hold: key scene — the journey begins ---
032.png,15

# --- Montage: building momentum ---
036.png,3
040.png,3
044.png,3
048.png,3
052.png,3
056.png,3
060.png,3
064.png,3
068.png,3
072.png,3
076.png,3
080.png,3
084.png,3
088.png,3
092.png,3

# --- Hold: turning point — narrator reflects ---
096.png,12

# --- Montage: rising action ---
100.png,3
104.png,3
108.png,3
112.png,3
116.png,3
120.png,3
124.png,3
128.png,3
132.png,3
136.png,3
140.png,3
144.png,3
148.png,3
152.png,3
156.png,3

# --- Hold: climax — longest pause ---
160.png,15

# --- Montage: resolution ---
164.png,3
168.png,3
172.png,3
176.png,3
180.png,3
184.png,3
188.png,3
192.png,3
196.png,3
200.png,3
204.png,3
208.png,3
212.png,3
216.png,3
220.png,3

# --- Ending: final hold ---
224.png,8
```

Total duration: approximately 260 seconds (~4.3 minutes).

To use it:

```bash
./teaser \
    -src /path/to/pngs \
    -timeline timeline.csv \
    -audio narration.wav \
    -out presentation.mp4
```

---

## Common Errors

### Missing image

```
timeline references missing file: workflow.png
```

The CSV references a file that does not exist in `-src`. Check the filename and path.

### Invalid duration

```
invalid duration for: workflow.png
```

Duration must be a positive number (integer or float). Check for typos or zero values.

### Empty timeline

```
timeline contains no entries
```

The CSV has no data rows after filtering comments and blank lines. Add at least one `image,duration` row.

### Crossfade too long

```
crossfade (3s) cannot exceed shortest clip (2s)
```

The `-fade` value is longer than the shortest image duration in the timeline. Either reduce `-fade` or increase the shortest clip duration.

### Malformed CSV

```
invalid timeline format, expected: image,duration
```

The header row is missing or malformed. First line must be exactly `image,duration`.

### Duration ignored

```
warning: -duration ignored because -timeline is provided
```

Not an error — just informational. In timeline mode, the CSV controls timing.

---

## Architecture

```text
PNG files
    |
    v
Discover (scan or CSV)
    |
    v
Resize (CatmullRom, pad to uniform width)
    |
    v
Sequence (per-clip durations, crossfades)
    |
    v
Fade in/out (first/last clip)
    |
    v
Audio (loop, trim, volume, fade)
    |
    v
Encode (H.264, CRF 20, faststart)
    |
    v
teaser.mp4
```

All rendering uses [MovieGo](https://github.com/mowshon/moviego/v2) which shells out to ffmpeg.
