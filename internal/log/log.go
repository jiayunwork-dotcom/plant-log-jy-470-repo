package log

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

// Entry is a single care-log row.
type Entry struct {
	Date   string // YYYY-MM-DD
	Plant  string
	Action string
	Note   string
}

// ParseLog reads a care-log CSV with header date,plant,action,note.
// It returns the parsed entries or an error for unreadable files or malformed rows.
func ParseLog(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open log: %w", err)
	}
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // allow variable widths; we validate each row manually
	rows, err := r.ReadAll()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("read csv: %w", err)
	}
	f.Close()

	if len(rows) == 0 {
		return []Entry{}, nil
	}

	// Tolerate a UTF-8 BOM on the first cell (common for CSV edited on Windows).
	if len(rows[0]) > 0 {
		rows[0][0] = strings.TrimPrefix(rows[0][0], "\ufeff")
	}

	start := 0
	if strings.ToLower(rows[0][0]) == "date" {
		start = 1
	}

	out := make([]Entry, 0, len(rows)-start)
	for i := start; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 || (len(row) == 1 && strings.TrimSpace(row[0]) == "") {
			continue // skip blank lines
		}
		if len(row) < 4 {
			return nil, fmt.Errorf("row %d: need 4 fields, got %d", i+1, len(row))
		}
		out = append(out, Entry{
			Date:   strings.TrimSpace(row[0]),
			Plant:  strings.TrimSpace(row[1]),
			Action: strings.TrimSpace(row[2]),
			Note:   strings.TrimSpace(row[3]),
		})
	}
	return out, nil
}

// ByPlant groups entries by plant name. It is safe for nil or empty input.
func ByPlant(entries []Entry) map[string][]Entry {
	out := make(map[string][]Entry)
	for _, e := range entries {
		out[e.Plant] = append(out[e.Plant], e)
	}
	return out
}

// IsWaterAction reports whether the action denotes a watering event.
func IsWaterAction(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "water", "浇水":
		return true
	}
	return false
}

// LastWatering returns the most recent watering date (YYYY-MM-DD) among the
// given entries, or "" when there is no watering record.
func LastWatering(entries []Entry) string {
	latest := ""
	for _, e := range entries {
		if !IsWaterAction(e.Action) {
			continue
		}
		if e.Date > latest {
			latest = e.Date
		}
	}
	return latest
}
