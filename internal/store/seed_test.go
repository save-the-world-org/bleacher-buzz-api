package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

func TestSeedRosterStartsAnEmptyVolume(t *testing.T) {
	dir := t.TempDir()
	seeded, err := SeedRoster(dir)
	if err != nil || !seeded {
		t.Fatalf("SeedRoster on an empty volume = %v, %v; want true, nil", seeded, err)
	}
	got, err := NewRosters(dir).Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := roster.Sample()
	if got.Team.Name != want.Team.Name || len(got.Players) != len(want.Players) || got.UpdatedAt.IsZero() {
		t.Errorf("after the seed: team %q with %d players, updated %v; want %q with %d, and a time",
			got.Team.Name, len(got.Players), got.UpdatedAt, want.Team.Name, len(want.Players))
	}

	again, err := SeedRoster(dir)
	if err != nil || again {
		t.Errorf("a second SeedRoster = %v, %v; want false, nil", again, err)
	}
}

// A coach's roster, or any file a person put on the volume, empty or not, is
// never replaced by the sample.
func TestSeedRosterLeavesAnyRosterAlone(t *testing.T) {
	ctx := context.Background()

	dir := t.TempDir()
	coach := roster.Roster{Team: roster.Team{Name: "Test Team"}, Players: []roster.Player{{Name: "Pat Sample"}}}
	if _, err := NewRosters(dir).Put(ctx, coach); err != nil {
		t.Fatal(err)
	}
	if seeded, err := SeedRoster(dir); err != nil || seeded {
		t.Fatalf("SeedRoster over a coach's roster = %v, %v; want false, nil", seeded, err)
	}
	got, err := NewRosters(dir).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Team.Name != "Test Team" || len(got.Players) != 1 {
		t.Errorf("the coach's roster changed: team %q with %d players", got.Team.Name, len(got.Players))
	}

	empty := t.TempDir()
	path := filepath.Join(empty, RosterFile)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if seeded, err := SeedRoster(empty); err != nil || seeded {
		t.Fatalf("SeedRoster over an empty file = %v, %v; want false, nil", seeded, err)
	}
	if raw, err := os.ReadFile(path); err != nil || len(raw) != 0 {
		t.Errorf("the empty file now holds %d bytes (%v)", len(raw), err)
	}
}
