package care

import (
	"fmt"
	"time"
)

// DateLayout is the canonical date format used across the app.
const DateLayout = "2006-01-02"

// DefaultPeriods maps a plant species to its watering period in days.
var DefaultPeriods = map[string]int{
	"多肉":   14,
	"绿萝":   3,
	"龟背竹":  7,
	"君子兰":  10,
}

// fallbackPeriod is applied to unknown species.
const fallbackPeriod = 7

// PeriodFor returns the watering period (days) for a species.
func PeriodFor(species string) (int, bool) {
	d, ok := DefaultPeriods[species]
	return d, ok
}

// NextWatering returns the date by which the plant should next be watered,
// computed as the last watering date plus the species period.
// An invalid date string yields an error.
func NextWatering(lastDate, species string) (time.Time, error) {
	parsed, err := time.Parse(DateLayout, lastDate)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse last date: %w", err)
	}
	period, ok := PeriodFor(species)
	if !ok {
		period = fallbackPeriod
	}
	return parsed.AddDate(0, 0, period), nil
}

// NeedsWater reports whether the plant should be watered by byDate.
// lastWatering is the most recent watering date (empty means never watered).
func NeedsWater(plant string, byDate time.Time, lastWatering, species string) (bool, error) {
	if plant == "" {
		return false, fmt.Errorf("empty plant name")
	}
	if lastWatering == "" {
		// Never watered before: it needs water.
		return true, nil
	}
	next, err := NextWatering(lastWatering, species)
	if err != nil {
		return false, err
	}
	return !next.After(byDate), nil
}
