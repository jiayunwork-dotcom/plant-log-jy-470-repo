package report

import (
	"testing"
	"time"

	"plant-log/internal/care"
	"plant-log/internal/log"
)

func TestDueReport(t *testing.T) {
	by, _ := time.Parse(care.DateLayout, "2026-08-20")
	entries := []log.Entry{
		{Date: "2026-08-05", Plant: "多肉", Action: "water"},
		{Date: "2026-08-18", Plant: "绿萝", Action: "water"},
		{Date: "2026-08-15", Plant: "君子兰", Action: "water"},
		{Date: "2026-08-14", Plant: "仙人掌", Action: "mist"},
	}
	d := DueReport(entries, by)

	for _, it := range append(d.Overdue, d.Soon...) {
		if it.Plant == "君子兰" {
			t.Fatalf("君子兰 should not be listed")
		}
	}

	foundSoon := false
	for _, it := range d.Soon {
		if it.Plant == "绿萝" {
			foundSoon = true
			if it.DaysLeft != 1 {
				t.Fatalf("绿萝 daysLeft want 1 got %d", it.DaysLeft)
			}
		}
	}
	if !foundSoon {
		t.Fatalf("绿萝 expected in Soon")
	}

	foundOver := false
	for _, it := range d.Overdue {
		if it.Plant == "多肉" {
			foundOver = true
			if it.DaysLeft != -1 {
				t.Fatalf("多肉 daysLeft want -1 got %d", it.DaysLeft)
			}
		}
	}
	if !foundOver {
		t.Fatalf("多肉 expected in Overdue")
	}

	foundCactus := false
	for _, it := range d.Overdue {
		if it.Plant == "仙人掌" {
			foundCactus = true
		}
	}
	if !foundCactus {
		t.Fatalf("仙人掌 (never watered) expected in Overdue")
	}
}
