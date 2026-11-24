package usage

import (
	"path/filepath"
	"testing"
	"time"
)

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestAddSplitsByLocalDay(t *testing.T) {
	b := Open(filepath.Join(t.TempDir(), "usage.json"))
	b.Add("a", 10, 100, at("2026-11-22 23:59"))
	b.Add("a", 1, 2, at("2026-11-23 00:00"))
	b.Add("a", 1, 2, at("2026-11-23 12:00"))
	e, _ := b.Get("a")
	if len(e.Days) != 2 || e.Days[0].Total() != 110 || e.Days[1].Up != 2 || e.Days[1].Down != 4 {
		t.Fatalf("days = %+v", e.Days)
	}
	if e.Total() != 116 {
		t.Fatalf("total = %d", e.Total())
	}
	if d := e.Day(at("2026-11-23 18:00")); d.Total() != 6 {
		t.Fatalf("today = %+v", d)
	}
}

func TestTrimKeepsLifetime(t *testing.T) {
	b := Open(filepath.Join(t.TempDir(), "usage.json"))
	start := at("2026-01-01 12:00")
	for i := 0; i < 120; i++ {
		b.Add("a", 1, 1, start.AddDate(0, 0, i))
	}
	e, _ := b.Get("a")
	if len(e.Days) != KeepDays {
		t.Fatalf("kept %d days", len(e.Days))
	}
	if e.Total() != 240 {
		t.Fatalf("lifetime = %d", e.Total())
	}
}

func TestSyncSaveReload(t *testing.T) {
	p := filepath.Join(t.TempDir(), "usage.json")
	b := Open(p)
	now := at("2026-11-23 10:00")
	b.Sync([]string{"a", "b"}, now)
	b.Add("a", 5, 5, now)
	b.Sync([]string{"a"}, now) // b deleted
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	r := Open(p)
	if _, ok := r.Get("b"); ok {
		t.Fatal("b should be gone")
	}
	e, ok := r.Get("a")
	if !ok || e.Total() != 10 || !e.Added.Equal(now) {
		t.Fatalf("a = %+v", e)
	}
	up, down := e.Month(at("2026-11-30 10:00"))
	if up+down != 10 {
		t.Fatalf("month = %d", up+down)
	}
	r.Reset("a", at("2026-11-24 10:00"))
	if e, _ := r.Get("a"); e.Total() != 0 || len(e.Days) != 0 {
		t.Fatalf("after reset %+v", e)
	}
}
