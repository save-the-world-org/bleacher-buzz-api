package roster

import (
	"regexp"
	"strings"
	"testing"
)

// The sample is stored like a coach's roster and read by every family: it must
// be storable, invented in the repository's own way, and its allergies must
// never name a child, since the snack sheet shows them to every role.
func TestSampleIsStorableAndInvented(t *testing.T) {
	s := Sample()
	if err := s.Validate(); err != nil {
		t.Fatalf("the sample does not validate: %v", err)
	}
	if len(s.Players) == 0 || len(s.Team.Coaches) == 0 {
		t.Fatalf("the sample has %d players and %d coaches", len(s.Players), len(s.Team.Coaches))
	}

	fiction := regexp.MustCompile(`^\(555\) 010-01[0-9]{2}$`)
	phone := func(who, p string) {
		if p != "" && !fiction.MatchString(p) {
			t.Errorf("%s: %q is not a (555) 010-01xx number", who, p)
		}
	}
	email := func(who, e string) {
		if e != "" && !strings.HasSuffix(e, "@example.com") {
			t.Errorf("%s: %q is not an example.com address", who, e)
		}
	}
	for _, c := range s.Team.Coaches {
		phone(c.Name, c.Phone)
		email(c.Name, c.Email)
	}

	sizes := map[string]bool{"Youth Small": true, "Youth Medium": true}
	numbers := map[int]bool{}
	for _, p := range s.Players {
		email(p.Name, p.GuardianEmail)
		if p.EmergencyContact != nil {
			phone(p.Name, p.EmergencyContact.Home)
			phone(p.Name, p.EmergencyContact.Cell)
		}
		if !sizes[p.UniformSize] {
			t.Errorf("%s: uniform size %q is not one the app offers", p.Name, p.UniformSize)
		}
		if numbers[p.Number] {
			t.Errorf("%s: number %d is taken twice", p.Name, p.Number)
		}
		numbers[p.Number] = true
		for _, q := range s.Players {
			first := strings.Fields(q.Name)[0]
			if strings.Contains(p.Allergies, first) {
				t.Errorf("%s's allergies name %s: every family reads them on the snack sheet", p.Name, first)
			}
		}
	}
}
