Use this prompt for the coding agent:

````text
Build a small, production-quality Go CLI program that creates a synchronized slideshow video from:

- `audio.mp3` — the default input audio file
- `timeline.csv` — the image timing file
- PNG images referenced by `timeline.csv`

The goal is the same style of simple audio/image synchronization workflow we used for the CockroachDB hackathon.

## Input CSV format

The CSV has exactly two columns:

```csv
pic,time
S01-business-context.png,00:13
S02-the-ask-nutrient.png,00:31
S03-insufficient-evidence.png,00:37
S04-adaptive-investigation.png,00:43
S05-evidence-mismatch.png,00:48
S06-human-authority.png,00:53
S07-audit-trail.png,00:57
S08-feasibility-close.png,01:07
````

Interpret the `time` value as the **end timestamp for that image**.

Therefore:

* first image starts at `00:00` and ends at `00:13`
* second image starts at `00:13` and ends at `00:31`
* third image starts at `00:31` and ends at `00:37`
* etc.
* the final image starts at its previous timestamp and remains on screen until the **end of the audio**

For the example above:

```text
S01 = 00:00–00:13
S02 = 00:13–00:31
S03 = 00:31–00:37
S04 = 00:37–00:43
S05 = 00:43–00:48
S06 = 00:48–00:53
S07 = 00:53–00:57
S08 = 00:57–audio_end
```

The audio is approximately 1:19, so do NOT artificially end the video at 1:07. The final image must remain visible until the MP3 finishes.

## Requirements

### CLI

Create a Go command-line program, for example:

```bash
go run . \
  --audio audio.mp3 \
  --timeline timeline.csv \
  --output doctrust-demo.mp4
```

Also make these defaults work:

```bash
go run .
```

which should assume:

```text
audio.mp3
timeline.csv
output.mp4
```

### Video generation

Use `ffmpeg` as the underlying video encoder/process rather than implementing video encoding from scratch in Go.

The Go program should:

1. Validate that `audio.mp3` exists.
2. Validate that `timeline.csv` exists.
3. Parse the CSV.
4. Validate every referenced image exists.
5. Parse timestamps in `MM:SS` format.
6. Ensure timestamps are strictly increasing.
7. Determine each image's start/end interval.
8. Determine the audio duration using `ffprobe`.
9. Make the final image continue through the exact end of the audio.
10. Generate a single MP4 containing:

* the images in the specified order
* the MP3 audio
* exact timing based on the CSV

11. Ensure the video duration matches the audio duration.
12. Avoid looping or trimming the audio unnecessarily.
13. Preserve image quality as much as practical.

### Image handling

Images may have different dimensions or aspect ratios.

Normalize them into a consistent 16:9 video canvas, preferably:

```text
1920x1080
```

Do not distort images.

Use a sensible fit strategy such as:

* scale to fit while preserving aspect ratio
* pad the remaining area

The result should look clean and professional.

Do NOT add:

* captions
* subtitles
* transitions
* watermarks
* background music
* visual effects

This is deliberately a simple image-per-time-range slideshow.

### Audio

Use the supplied `audio.mp3` as the only audio track.

The audio should begin at 00:00.

The output video should end when the audio ends.

If the final CSV timestamp is earlier than the audio duration, keep the final image displayed until audio completion.

If the timeline extends beyond the audio duration, fail with a clear validation error rather than silently producing unexpected behavior.

### Reliability

The program should fail clearly for:

* missing audio file
* missing CSV
* malformed CSV
* missing image
* invalid timestamp
* duplicate/non-increasing timestamps
* timeline extending beyond audio duration
* missing `ffmpeg`
* missing `ffprobe`

Return useful error messages.

### Implementation

Keep the Go code simple and maintainable.

Prefer:

```text
main.go
```

plus small helper files/packages only when genuinely useful.

Do not introduce unnecessary frameworks or dependencies.

Use `os/exec` to invoke `ffmpeg` and `ffprobe`.

Generate temporary files safely and clean them up afterward.

Avoid shell-specific constructs so the program works on normal Linux environments.

### Important timing detail

The CSV timestamps are **image end times**, not image start times.

For example:

```csv
pic,time
A.png,00:10
B.png,00:20
C.png,00:30
```

means:

```text
A: 0–10 sec
B: 10–20 sec
C: 20 sec–audio end
```

Do not interpret `00:13` as "show this image starting at 13 seconds."

### Output

Produce:

```text
output.mp4
```

using a broadly compatible H.264/AAC format suitable for uploading to a hackathon submission or sharing online.

Use sensible encoding settings that prioritize compatibility and good visual quality without creating an unnecessarily huge file.

Also provide a short README explaining:

```bash
go run .
```

and the CSV format.

Finally, test the program against the supplied timeline and images and verify:

* image ordering is correct
* timing boundaries are correct
* final image lasts until audio end
* audio is present
* output duration matches audio duration
* generated MP4 can be opened successfully

Do not over-engineer this. The objective is a dependable, tiny utility that turns `audio.mp3 + timeline.csv + PNGs` into a correctly synchronized MP4.

```

The key detail is the **end-time semantics**: `00:13` means S01 stays on screen for the first 13 seconds, then S02 begins at exactly 00:13.
```

