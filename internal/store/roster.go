package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

// RosterFile is the roster's file in the data directory.
const RosterFile = "roster.json"

// Rosters keeps one team's roster, whole, in RosterFile.
type Rosters struct {
	path string
	mu   sync.RWMutex
}

// NewRosters keeps the roster in dir (store.CheckDir it first).
func NewRosters(dir string) *Rosters {
	return &Rosters{path: filepath.Join(dir, RosterFile)}
}

// Get returns the stored roster. A missing file is an empty roster, not an
// error, so the api works before the first write.
func (s *Rosters) Get(context.Context) (roster.Roster, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var r roster.Roster
	if err := readJSON(s.path, &r); err != nil {
		return roster.Roster{Players: []roster.Player{}}, err
	}
	if r.Players == nil {
		r.Players = []roster.Player{}
	}
	return r, nil
}

// SeedRoster writes roster.Sample to dir's RosterFile when that file does not
// exist, and reports whether it did. It runs once, at start, before the api
// serves. Any file already there, even an empty one, is left as it is: a
// coach's roster, or one a person put on the volume, is never replaced.
func SeedRoster(dir string) (bool, error) {
	path := filepath.Join(dir, RosterFile)
	if _, err := os.Lstat(path); err == nil {
		return false, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("check %s: %w", RosterFile, err)
	}
	r := roster.Sample()
	r.UpdatedAt = time.Now().UTC().Truncate(time.Second)
	if err := writeJSON(path, r); err != nil {
		return false, err
	}
	return true, nil
}

// Put replaces the stored roster and returns it as stored.
func (s *Rosters) Put(_ context.Context, r roster.Roster) (roster.Roster, error) {
	r.UpdatedAt = time.Now().UTC().Truncate(time.Second)
	if r.Players == nil {
		r.Players = []roster.Player{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := writeJSON(s.path, r); err != nil {
		return roster.Roster{}, err
	}
	return r, nil
}
