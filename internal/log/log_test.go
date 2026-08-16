package log

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp: %v", err)
	}
	return p
}

func TestParseLog(t *testing.T) {
	good := "date,plant,action,note\n2026-08-01,多肉,water,first\n2026-08-10,绿萝,water,ok\n"
	p := writeTemp(t, "good.csv", good)
	entries, err := ParseLog(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("want 2 entries, got %d", len(entries))
	}
	if entries[0].Plant != "多肉" || entries[1].Action != "water" {
		t.Fatalf("unexpected parsed content: %+v", entries)
	}

	// A row with too few fields must yield an error.
	bad := "date,plant,action,note\n2026-08-01,多肉,water\n"
	pb := writeTemp(t, "bad.csv", bad)
	if _, err := ParseLog(pb); err == nil {
		t.Fatalf("expected error for malformed row")
	}

	// An empty file yields an empty slice, not a panic.
	pe := writeTemp(t, "empty.csv", "")
	ent, err := ParseLog(pe)
	if err != nil {
		t.Fatalf("unexpected error on empty file: %v", err)
	}
	if len(ent) != 0 {
		t.Fatalf("want empty slice, got %d", len(ent))
	}
}

func TestByPlant(t *testing.T) {
	in := []Entry{
		{Date: "2026-08-01", Plant: "多肉", Action: "water"},
		{Date: "2026-08-02", Plant: "绿萝", Action: "water"},
		{Date: "2026-08-03", Plant: "多肉", Action: "mist"},
	}
	got := ByPlant(in)
	if len(got["多肉"]) != 2 {
		t.Fatalf("want 2 多肉 entries, got %d", len(got["多肉"]))
	}
	if len(got["绿萝"]) != 1 {
		t.Fatalf("want 1 绿萝 entry, got %d", len(got["绿萝"]))
	}

	// nil and empty input return a usable (non-nil) empty map.
	if ByPlant(nil) == nil {
		t.Fatalf("want non-nil map for nil input")
	}
	if len(ByPlant([]Entry{})) != 0 {
		t.Fatalf("want empty map for empty input")
	}
}
