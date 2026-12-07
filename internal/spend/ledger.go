// Package spend keeps a local ledger of the estimated money spent on Gemini
// today. The costs are estimates per call, not Google's bill.
package spend

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Cents is an amount of US money in cents. Whole cents keep the sums exact.
type Cents int64

// Dollars gives c in dollars, for example 0.31.
func (c Cents) Dollars() float64 { return float64(c) / 100 }

// String gives c as dollars, for example "$0.31".
func (c Cents) String() string { return fmt.Sprintf("$%d.%02d", c/100, c%100) }

// Ledger is today's estimated spend, saved in one JSON file. A new day
// starts at zero. It is safe for concurrent use.
type Ledger struct {
	path string
	now  func() time.Time

	mu     sync.Mutex
	loaded bool
	entry  entry
	held   Cents // the cost of the jobs in flight, from Reserve
}

// entry is the content of the ledger file.
type entry struct {
	Day   string `json:"day"` // YYYY-MM-DD in local time
	Cents Cents  `json:"cents"`
}

// NewLedger returns a Ledger saved at path. now tells the time; a day is a
// calendar day in now's location.
func NewLedger(path string, now func() time.Time) *Ledger {
	return &Ledger{path: path, now: now}
}

// Today returns the day and what was spent on it so far.
func (l *Ledger) Today() (day string, spent Cents, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.sync(); err != nil {
		return "", 0, err
	}
	return l.entry.Day, l.entry.Cents, nil
}

// Reserve holds cost for a job that is about to call Gemini, so that jobs
// at the same time cannot together pass limit. It refuses (ok is false)
// when today's spend, plus the cost that other jobs hold, plus cost would
// pass limit. spent is today's spend so far, and held is what other jobs
// hold. After ok, call release when the job ends. The job records what it
// really spends with Add.
func (l *Ledger) Reserve(cost, limit Cents) (release func(), spent, held Cents, ok bool, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.sync(); err != nil {
		return nil, 0, 0, false, err
	}
	if l.entry.Cents+l.held+cost > limit {
		return nil, l.entry.Cents, l.held, false, nil
	}
	l.held += cost
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.held -= cost
		})
	}, l.entry.Cents, l.held - cost, true, nil
}

// Add records c spent today and saves the ledger.
func (l *Ledger) Add(c Cents) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.sync(); err != nil {
		return err
	}
	l.entry.Cents += c
	return l.save()
}

// sync reads the file on first use, and starts at zero on a new day.
func (l *Ledger) sync() error {
	if !l.loaded {
		data, err := os.ReadFile(l.path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return fmt.Errorf("read the spend ledger: %w", err)
		default:
			if err := json.Unmarshal(data, &l.entry); err != nil {
				return fmt.Errorf("read the spend ledger %s: %w", l.path, err)
			}
		}
		l.loaded = true
	}
	if today := l.now().Format(time.DateOnly); l.entry.Day != today {
		l.entry = entry{Day: today}
	}
	return nil
}

// save writes the ledger to a temp file and renames it into place, so a
// crash never leaves half a file.
func (l *Ledger) save() error {
	data, err := json.Marshal(l.entry)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return fmt.Errorf("save the spend ledger: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(l.path), ".spend-*.json")
	if err != nil {
		return fmt.Errorf("save the spend ledger: %w", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("save the spend ledger: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("save the spend ledger: %w", err)
	}
	if err := os.Rename(tmp.Name(), l.path); err != nil {
		return fmt.Errorf("save the spend ledger: %w", err)
	}
	return nil
}
