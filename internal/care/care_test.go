package care

import (
	"testing"
	"time"
)

func TestNextWatering(t *testing.T) {
	next, err := NextWatering("2026-08-01", "绿萝")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Date(2026, 8, 4, 0, 0, 0, 0, time.UTC)
	if !next.Equal(want) {
		t.Fatalf("绿萝 next watering want %s got %s", want.Format(DateLayout), next.Format(DateLayout))
	}

	// Unknown species falls back to the default period.
	next2, err := NextWatering("2026-08-01", "外星植物")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if next2.Day() != 8 {
		t.Fatalf("fallback period want day 8 got %d", next2.Day())
	}

	// An invalid date string yields an error.
	if _, err := NextWatering("not-a-date", "绿萝"); err == nil {
		t.Fatalf("expected error for invalid date")
	}
}

func TestNeedsWater(t *testing.T) {
	by, _ := time.Parse(DateLayout, "2026-08-20")

	// Overdue: last watering far enough in the past.
	need, err := NeedsWater("多肉", by, "2026-08-01", "多肉")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !need {
		t.Fatalf("多肉 should need water by 2026-08-20")
	}

	// Not yet due.
	ok, err := NeedsWater("绿萝", by, "2026-08-19", "绿萝")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatalf("绿萝 should not yet need water by 2026-08-20")
	}

	// No watering record is handled safely (needs water, no error/panic).
	never, err := NeedsWater("仙人掌", by, "", "仙人掌")
	if err != nil {
		t.Fatalf("unexpected error on empty record: %v", err)
	}
	if !never {
		t.Fatalf("never-watered plant should need water")
	}

	// An invalid last-date string yields an error.
	if _, err := NeedsWater("多肉", by, "bad", "多肉"); err == nil {
		t.Fatalf("expected error for invalid last date")
	}
}
