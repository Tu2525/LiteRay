// Package usage keeps per-server traffic history in usage.json: daily rows
// (local calendar days, last KeepDays) plus a lifetime total that never trims.
// It is separate from config.json so frequent writes don't rewrite settings.
package usage

import (
	"bytes"
	"encoding/json"
	"os"
	"sort"
	"sync"
	"time"
)

// KeepDays is how many daily rows are kept per server.
const KeepDays = 90

const dateFmt = "2006-01-02"

type Day struct {
	Date string `json:"date"` // local date, YYYY-MM-DD
	Up   uint64 `json:"up"`
	Down uint64 `json:"down"`
}

func (d Day) Total() uint64 { return d.Up + d.Down }

type Entry struct {
	Added time.Time `json:"added"`
	Up    uint64    `json:"up"`
	Down  uint64    `json:"down"`
	Days  []Day     `json:"days,omitempty"` // oldest first
}

func (e Entry) Total() uint64 { return e.Up + e.Down }

// Day returns the row for t's local date (zero if none).
func (e Entry) Day(t time.Time) Day {
	key := t.Format(dateFmt)
	for i := len(e.Days) - 1; i >= 0; i-- {
		if e.Days[i].Date == key {
			return e.Days[i]
		}
	}
	return Day{Date: key}
}

// Month sums the rows in t's local calendar month.
func (e Entry) Month(t time.Time) (up, down uint64) {
	prefix := t.Format("2006-01-")
	for _, d := range e.Days {
		if len(d.Date) >= len(prefix) && d.Date[:len(prefix)] == prefix {
			up += d.Up
			down += d.Down
		}
	}
	return
}

// Book is the set of entries, keyed by server ID, and its file.
type Book struct {
	mu    sync.Mutex
	path  string
	m     map[string]*Entry
	dirty bool
}

// Open loads path; a missing or unreadable file starts an empty book.
func Open(path string) *Book {
	b := &Book{path: path, m: map[string]*Entry{}}
	raw, err := os.ReadFile(path)
	if err == nil {
		raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
		var m map[string]*Entry
		if json.Unmarshal(raw, &m) == nil {
			for id, e := range m {
				if e != nil {
					b.m[id] = e
				}
			}
		}
	}
	return b
}

// Sync makes the book match the server list: missing IDs get an entry added
// now (this is also the backfill for servers that predate usage tracking),
// and entries for servers that no longer exist are dropped.
func (b *Book) Sync(ids []string, now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	keep := make(map[string]bool, len(ids))
	for _, id := range ids {
		keep[id] = true
		if b.m[id] == nil {
			b.m[id] = &Entry{Added: now}
			b.dirty = true
		}
	}
	for id := range b.m {
		if !keep[id] {
			delete(b.m, id)
			b.dirty = true
		}
	}
}

// Add credits bytes to id on now's local date.
func (b *Book) Add(id string, up, down uint64, now time.Time) {
	if id == "" || up == 0 && down == 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	e := b.m[id]
	if e == nil {
		e = &Entry{Added: now}
		b.m[id] = e
	}
	e.Up += up
	e.Down += down
	key := now.Format(dateFmt)
	if n := len(e.Days); n > 0 && e.Days[n-1].Date == key {
		e.Days[n-1].Up += up
		e.Days[n-1].Down += down
	} else {
		e.Days = append(e.Days, Day{Date: key, Up: up, Down: down})
		sort.SliceStable(e.Days, func(i, j int) bool { return e.Days[i].Date < e.Days[j].Date })
		trim(e, now)
	}
	b.dirty = true
}

func trim(e *Entry, now time.Time) {
	cutoff := now.AddDate(0, 0, -(KeepDays - 1)).Format(dateFmt)
	i := 0
	for i < len(e.Days) && e.Days[i].Date < cutoff {
		i++
	}
	if i > 0 {
		e.Days = append([]Day(nil), e.Days[i:]...)
	}
}

// Get returns a copy of id's entry.
func (b *Book) Get(id string) (Entry, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	e := b.m[id]
	if e == nil {
		return Entry{}, false
	}
	c := *e
	c.Days = append([]Day(nil), e.Days...)
	return c, true
}

// Reset wipes id's history and restarts "since" from now.
func (b *Book) Reset(id string, now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.m[id] = &Entry{Added: now}
	b.dirty = true
}

// Save writes the file if anything changed since the last save.
func (b *Book) Save() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.dirty {
		return nil
	}
	raw, err := json.MarshalIndent(b.m, "", "  ")
	if err != nil {
		return err
	}
	tmp := b.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, b.path); err != nil {
		return err
	}
	b.dirty = false
	return nil
}
