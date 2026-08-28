# slideshow

A small Go CLI that creates a synchronized slideshow video from an audio file, a timeline CSV, and PNG images.

## Usage

```bash
go run .
```

This uses the default inputs (`audio.mp3`, `timeline.csv`) and writes `output.mp4`.

### Custom paths

```bash
go run . \
  --audio audio.mp3 \
  --timeline timeline.csv \
  --output output.mp4
```

## Timeline CSV format

The CSV has exactly two columns: `pic` and `time`.

```csv
pic,time
S01-business-context.png,00:13
S02-the-ask-nutrient.png,00:31
S03-insufficient-evidence.png,00:37
```

The `time` value is the **end timestamp** for that image in `MM:SS` format.

- First image starts at `00:00` and ends at its timestamp.
- Each subsequent image starts where the previous one ended.
- The final image remains on screen until the audio finishes.

## Requirements

- Go 1.21+
- `ffmpeg` and `ffprobe` installed and in PATH

## Output

- 1280x800 resolution
- H.264 video / AAC audio
- Images scaled to fit without distortion, centered on black canvas
- Video duration matches audio duration exactly
