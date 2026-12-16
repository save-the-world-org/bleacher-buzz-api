package store

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

func TestCheckDir(t *testing.T) {
	dir := t.TempDir()
	if err := CheckDir(dir); err != nil {
		t.Fatalf("a writable directory: %v", err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("the write check left %d files behind", len(left))
	}

	if err := CheckDir(""); err == nil || !strings.Contains(err.Error(), "DATA_DIR is not set") {
		t.Errorf("empty DATA_DIR: %v", err)
	}
	if err := CheckDir(filepath.Join(dir, "missing")); err == nil {
		t.Error("a missing directory must fail")
	}
	file := filepath.Join(dir, "a-file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckDir(file); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("a file: %v", err)
	}

	if os.Geteuid() == 0 {
		t.Skip("root writes anywhere: the read-only case needs an ordinary user")
	}
	ro := filepath.Join(dir, "read-only")
	if err := os.Mkdir(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o700) })
	if err := CheckDir(ro); err == nil || !strings.Contains(err.Error(), "not writable") {
		t.Errorf("a read-only directory: %v", err)
	}
}

func TestGetBeforeTheFirstWriteIsAnEmptyRoster(t *testing.T) {
	r, err := NewRosters(t.TempDir()).Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r.Players == nil || len(r.Players) != 0 || r.Team.Name != "" {
		t.Errorf("want an empty roster with players [], got %+v", r)
	}
}

func TestRosterRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := NewRosters(dir)
	ctx := context.Background()
	in := roster.Roster{
		Team: roster.Team{
			League:  "sample-rec-league",
			Sport:   "soccer",
			Season:  "spring-2027",
			Name:    "Team Blue",
			Coaches: []roster.Coach{{Name: "Sam Coach", Email: "sam.coach@example.com"}},
		},
		Players: []roster.Player{{
			Name:             "Avery Sample",
			UniformSize:      "Youth Small",
			GuardianEmail:    "pat.sample@example.com",
			EmergencyContact: &roster.Contact{Name: "Pat Sample", Home: "(555) 010-0100"},
			Allergies:        "Tree nuts, anaphylaxis",
		}},
	}
	saved, err := s.Put(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if saved.UpdatedAt.IsZero() {
		t.Error("Put must stamp updatedAt")
	}
	got, err := s.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Team.Name != "Team Blue" || len(got.Players) != 1 || got.Players[0].Allergies != "Tree nuts, anaphylaxis" ||
		got.Players[0].EmergencyContact == nil || !got.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Errorf("round trip lost data: %+v", got)
	}

	// The file is the JSON the api serves, and nothing else is left in the directory.
	raw, err := os.ReadFile(filepath.Join(dir, RosterFile))
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(raw) {
		t.Errorf("%s is not valid JSON", RosterFile)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("want only %s in the directory, got %d entries", RosterFile, len(entries))
	}

	// A second save replaces the first, whole.
	if _, err := s.Put(ctx, roster.Roster{Team: roster.Team{Name: "Team Gold"}}); err != nil {
		t.Fatal(err)
	}
	got, _ = s.Get(ctx)
	if got.Team.Name != "Team Gold" || len(got.Players) != 0 || got.Players == nil {
		t.Errorf("the second save did not replace the first: %+v", got)
	}
}

// A damaged file must be an error, never an empty roster: read as empty, the
// next save would quietly replace a team's real roster with nothing.
func TestADamagedRosterIsAnError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, RosterFile), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewRosters(dir).Get(context.Background()); err == nil || !strings.Contains(err.Error(), "not valid JSON") {
		t.Errorf("want a JSON error, got %v", err)
	}
}

func TestClaimOnAFreshBoard(t *testing.T) {
	s := NewSnacks(t.TempDir())
	board, err := s.ClaimSnackSlot(context.Background(), "2027-04-10", roster.SnackSignup{Family: "Avery Sample", Note: "orange slices"})
	if err != nil {
		t.Fatal(err)
	}
	if board.Signups["2027-04-10"].Family != "Avery Sample" || board.UpdatedAt.IsZero() {
		t.Errorf("claim on a fresh board lost: %+v", board)
	}
	board, err = s.ClearSnackSlot(context.Background(), "2027-04-10")
	if err != nil || len(board.Signups) != 0 {
		t.Errorf("clear: %+v (%v)", board, err)
	}
}

// Parents are concurrent writers: every claim on its own date must land.
func TestConcurrentClaimsAllLand(t *testing.T) {
	s := NewSnacks(t.TempDir())
	ctx := context.Background()
	const n = 40
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := range n {
		wg.Go(func() {
			date := fmt.Sprintf("2027-05-%02d", i%28+1)
			if i >= 28 {
				date = fmt.Sprintf("2027-06-%02d", i-27)
			}
			if _, err := s.ClaimSnackSlot(ctx, date, roster.SnackSignup{Family: fmt.Sprintf("Family %d", i)}); err != nil {
				errs <- err
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	board, err := s.GetSnacks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Signups) != n {
		t.Errorf("want %d sign-ups, got %d: concurrent claims were lost", n, len(board.Signups))
	}
}

// The split is real only if snack traffic never writes the roster's file.
func TestSnackWritesNeverTouchTheRoster(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	if _, err := NewRosters(dir).Put(ctx, roster.Roster{Team: roster.Team{Name: "Team Blue"}}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dir, RosterFile))
	if err != nil {
		t.Fatal(err)
	}
	snacks := NewSnacks(dir)
	if _, err := snacks.ClaimSnackSlot(ctx, "2027-04-10", roster.SnackSignup{Family: "Avery Sample"}); err != nil {
		t.Fatal(err)
	}
	if _, err := snacks.ClearSnackSlot(ctx, "2027-04-10"); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(filepath.Join(dir, RosterFile))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("snack traffic rewrote the roster's file: the two datasets are not split")
	}
	if bytes.Contains(after, []byte("signups")) {
		t.Error("snack data leaked into the roster's file")
	}
}

func TestAdminsServeTheirList(t *testing.T) {
	list := roster.ParseAdminList("coach.one@example.com", "team.example.org")
	got, err := NewAdmins(list).GetAdmins(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !got.Allows("coach.one@example.com", "", true) || !got.Allows("someone@team.example.org", "team.example.org", true) {
		t.Errorf("the allowlist lost its entries: %+v", got)
	}
	empty, _ := NewAdmins(roster.AdminList{}).GetAdmins(context.Background())
	if empty.Allows("coach.one@example.com", "team.example.org", true) {
		t.Error("an empty allowlist must allow nobody")
	}
}
