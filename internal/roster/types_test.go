package roster

import (
	"encoding/json"
	"testing"
)

// Stored rosters predate coach contacts and hold plain name strings — both
// forms must decode, and re-encoding always emits objects.
func TestCoachUnmarshalLegacyAndObject(t *testing.T) {
	var team Team
	legacy := `{"name":"Team Blue","coaches":["Alex Coach","Sam Coach"]}`
	if err := json.Unmarshal([]byte(legacy), &team); err != nil {
		t.Fatalf("legacy form: %v", err)
	}
	if len(team.Coaches) != 2 || team.Coaches[0].Name != "Alex Coach" || team.Coaches[0].Phone != "" {
		t.Fatalf("legacy coaches mismatch: %+v", team.Coaches)
	}

	modern := `{"name":"Team Blue","coaches":[{"name":"Sam Coach","phone":"(303) 555-0100","email":"sam.coach@example.com"}]}`
	if err := json.Unmarshal([]byte(modern), &team); err != nil {
		t.Fatalf("object form: %v", err)
	}
	if team.Coaches[0].Email != "sam.coach@example.com" || team.Coaches[0].Phone == "" {
		t.Fatalf("object coaches mismatch: %+v", team.Coaches)
	}

	out, _ := json.Marshal(team)
	if string(out) == "" || out[0] != '{' {
		t.Fatal("marshal failed")
	}
	var round Team
	if err := json.Unmarshal(out, &round); err != nil {
		t.Fatalf("round trip: %v", err)
	}
	if round.Coaches[0].Name != "Sam Coach" {
		t.Fatalf("round trip mismatch: %+v", round.Coaches)
	}
}

// The schedule frames the stored calendar address, so only a Google Calendar
// embed is storable: anything else would put another page inside the app.
func TestValidateCalendarURL(t *testing.T) {
	base := Roster{Team: Team{Name: "Team Blue"}}
	for _, tc := range []struct {
		url string
		ok  bool
	}{
		{"", true},
		{"https://calendar.google.com/calendar/embed?src=example%40group.calendar.google.com&ctz=UTC", true},
		{"http://calendar.google.com/calendar/embed?src=x", false},
		{"https://calendar.google.com.evil.example/calendar/embed?src=x", false},
		{"https://evil.example/calendar/embed?src=x", false},
		{"https://calendar.google.com/calendar/u/0/r", false},
		{"https://someone@calendar.google.com/calendar/embed?src=x", false},
		{"javascript:alert(1)", false},
	} {
		r := base
		r.Team.CalendarURL = tc.url
		if err := r.Validate(); (err == nil) != tc.ok {
			t.Errorf("calendarUrl %q: Validate() = %v, want ok=%v", tc.url, err, tc.ok)
		}
	}
}
