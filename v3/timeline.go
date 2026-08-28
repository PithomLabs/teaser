package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Interval struct {
	Pic   string
	Start time.Duration
	End   time.Duration
}

func ParseTimestamp(ts string) (time.Duration, error) {
	parts := strings.Split(ts, ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid timestamp format %q: expected MM:SS", ts)
	}

	minutes, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("invalid minutes in %q: %w", ts, err)
	}

	seconds, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, fmt.Errorf("invalid seconds in %q: %w", ts, err)
	}

	if minutes < 0 || seconds < 0 || seconds >= 60 {
		return 0, fmt.Errorf("invalid timestamp %q: minutes must be >= 0, seconds must be 0-59", ts)
	}

	return time.Duration(minutes)*time.Minute + time.Duration(seconds)*time.Second, nil
}

func ComputeIntervals(entries []Entry, audioDuration time.Duration) ([]Interval, error) {
	intervals := make([]Interval, len(entries))

	for i, e := range entries {
		start, err := ParseTimestamp(e.Time)
		if err != nil {
			return nil, fmt.Errorf("entry %d (%s): %w", i+1, e.Pic, err)
		}

		if i > 0 && start <= intervals[i-1].Start {
			return nil, fmt.Errorf("entry %d (%s): timestamp %s is not greater than previous timestamp %s",
				i+1, e.Pic, e.Time, FormatDuration(intervals[i-1].Start))
		}

		var end time.Duration
		if i < len(entries)-1 {
			nextStart, err := ParseTimestamp(entries[i+1].Time)
			if err != nil {
				return nil, fmt.Errorf("entry %d (%s): %w", i+2, entries[i+1].Pic, err)
			}
			end = nextStart
		} else {
			end = audioDuration
		}

		intervals[i] = Interval{
			Pic:   e.Pic,
			Start: start,
			End:   end,
		}
	}

	if intervals[0].Start != 0 {
		return nil, fmt.Errorf("first entry must start at 00:00, got %s", FormatDuration(intervals[0].Start))
	}

	return intervals, nil
}

func FormatDuration(d time.Duration) string {
	totalSeconds := int(d.Seconds())
	minutes := totalSeconds / 60
	seconds := totalSeconds % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
