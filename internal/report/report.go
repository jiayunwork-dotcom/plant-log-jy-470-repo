package report

import (
	"time"

	"plant-log/internal/care"
	"plant-log/internal/log"
)

// Item is one plant's watering status on the target date.
type Item struct {
	Plant     string
	Species   string
	LastWater string
	NextWater string
	DaysLeft  int // days until next watering; negative means overdue
}

// Due is the result of a due/overdue scan.
type Due struct {
	Overdue []Item
	Soon    []Item
}

// soonWindow is how many days past byDate still counts as "soon".
const soonWindow = 0

// DueReport scans all entries and classifies each plant as overdue (next
// watering already due by byDate) or soon (due within soonWindow days after
// byDate). Plants with no watering record are treated as overdue.
func DueReport(entries []log.Entry, byDate time.Time) Due {
	out := Due{}
	if entries == nil {
		return out
	}
	byPlant := log.ByPlant(entries)
	for plant, es := range byPlant {
		species := plant // the plant field doubles as the species key
		last := log.LastWatering(es)
		var next time.Time
		var nextStr string
		if last == "" {
			next = byDate.AddDate(0, 0, -1) // force overdue
			nextStr = "—"
		} else {
			n, err := care.NextWatering(last, species)
			if err != nil {
				continue // skip unparseable record rather than crash
			}
			next = n
			nextStr = n.Format(care.DateLayout)
		}
		days := int(next.Sub(byDate).Hours() / 24)
		item := Item{
			Plant:     plant,
			Species:   species,
			LastWater: last,
			NextWater: nextStr,
			DaysLeft:  days,
		}
		if last == "" || days <= 0 {
			out.Overdue = append(out.Overdue, item)
		} else if days <= soonWindow {
			out.Soon = append(out.Soon, item)
		}
	}
	return out
}
