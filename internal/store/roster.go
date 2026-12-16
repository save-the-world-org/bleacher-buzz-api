package store

import (
	"context"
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
