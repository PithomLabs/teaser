package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

type Entry struct {
	Pic  string
	Time string
}

func ParseCSV(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open CSV: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("malformed CSV: %w", err)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("CSV is empty")
	}

	header := records[0]
	if len(header) != 2 || strings.TrimSpace(header[0]) != "pic" || strings.TrimSpace(header[1]) != "time" {
		return nil, fmt.Errorf("CSV header must be: pic,time")
	}

	var entries []Entry
	for i, row := range records[1:] {
		if len(row) != 2 {
			return nil, fmt.Errorf("row %d: expected 2 columns, got %d", i+2, len(row))
		}
		pic := strings.TrimSpace(row[0])
		time := strings.TrimSpace(row[1])
		if pic == "" || time == "" {
			return nil, fmt.Errorf("row %d: empty pic or time", i+2)
		}
		entries = append(entries, Entry{Pic: pic, Time: time})
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("CSV has no data rows")
	}

	return entries, nil
}
