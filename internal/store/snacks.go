package store

// Snack sign-ups live in their OWN file, not a second key beside the roster.
// Parents claiming slots are the app's concurrent writers; the coach rewrites
// the roster whole. Separate files mean separate locks, so snack traffic never
// waits on a roster save or rewrites it, and a bad write to one leaves the
// other alone. The file holds family names: it is data, never config, and
// never in git.

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

// SnacksFile is the snack sign-up board's file in the data directory.
const SnacksFile = "snacks.json"

// Snacks keeps the snack sign-up board in SnacksFile.
type Snacks struct {
	path string
	mu   sync.Mutex
}

// NewSnacks keeps the board in dir (store.CheckDir it first).
func NewSnacks(dir string) *Snacks {
	return &Snacks{path: filepath.Join(dir, SnacksFile)}
}

// GetSnacks returns the board; a missing file is an empty board, so the api
// works before the first sign-up.
func (s *Snacks) GetSnacks(context.Context) (roster.SnackBoard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

// ClaimSnackSlot sets the family on duty for a date (overwrites any holder:
// open and trust) and returns the updated board.
func (s *Snacks) ClaimSnackSlot(_ context.Context, date string, signup roster.SnackSignup) (roster.SnackBoard, error) {
	return s.mutate(func(b *roster.SnackBoard) { b.Signups[date] = signup })
}

// ClearSnackSlot opens a date back up and returns the updated board.
func (s *Snacks) ClearSnackSlot(_ context.Context, date string) (roster.SnackBoard, error) {
	return s.mutate(func(b *roster.SnackBoard) { delete(b.Signups, date) })
}

// mutate is a read-modify-write under the board's lock, so concurrent parent
// sign-ups on different dates all land.
func (s *Snacks) mutate(change func(*roster.SnackBoard)) (roster.SnackBoard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	board, err := s.read()
	if err != nil {
		return roster.SnackBoard{}, err
	}
	change(&board)
	board.UpdatedAt = time.Now().UTC().Truncate(time.Second)
	if err := writeJSON(s.path, board); err != nil {
		return roster.SnackBoard{}, err
	}
	return board, nil
}

// read is the board as stored; the caller holds the lock.
func (s *Snacks) read() (roster.SnackBoard, error) {
	var b roster.SnackBoard
	if err := readJSON(s.path, &b); err != nil {
		return roster.SnackBoard{Signups: map[string]roster.SnackSignup{}}, err
	}
	if b.Signups == nil {
		b.Signups = map[string]roster.SnackSignup{}
	}
	return b, nil
}
