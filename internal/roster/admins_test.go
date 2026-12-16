package roster

import "testing"

func TestAdminListAllows(t *testing.T) {
	list := AdminList{
		Emails:  []string{"coach.one@example.com", "coach.two@example.com"},
		Domains: []string{"team.example.org"},
	}

	cases := []struct {
		name     string
		email    string
		hd       string
		verified bool
		want     bool
	}{
		{"listed address", "coach.one@example.com", "", true, true},
		{"listed address, second entry", "coach.two@example.com", "", true, true},
		{"listed address, different case and spacing", "  Coach.One@Example.com ", "", true, true},
		{"workspace account in an allowed domain", "coach@team.example.org", "team.example.org", true, true},

		{"unlisted address", "someone@example.net", "", true, false},
		{"empty email", "", "", true, false},

		// The one that matters. A consumer Google Account can be created
		// against ANY address, including one at our domain, and it will have
		// no hd claim. Matching the email suffix instead of hd would hand
		// admin to whoever can receive a single confirmation mail there.
		{"consumer account whose address merely ENDS with the domain", "attacker@team.example.org", "", true, false},
		{"consumer account claiming the domain via a lookalike hd", "attacker@evil.com", "team.example.org.evil.com", true, false},

		// Verification is Google's assertion that the address is really the
		// user's. Without it, neither rule may fire.
		{"listed address but unverified", "coach.one@example.com", "", false, false},
		{"workspace domain but unverified", "coach@team.example.org", "team.example.org", false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := list.Allows(tc.email, tc.hd, tc.verified); got != tc.want {
				t.Errorf("Allows(%q, hd=%q, verified=%v) = %v, want %v", tc.email, tc.hd, tc.verified, got, tc.want)
			}
		})
	}
}

func TestAdminListEmptyAllowsNobody(t *testing.T) {
	var empty AdminList
	if !empty.Empty() {
		t.Fatal("zero AdminList should report Empty")
	}
	// No ADMIN_EMAILS and no ADMIN_DOMAINS give this. It must not be an open door.
	for _, hd := range []string{"", "team.example.org", "example.net"} {
		if empty.Allows("coach.one@example.com", hd, true) {
			t.Errorf("empty allowlist admitted a verified account (hd=%q)", hd)
		}
	}
}

// Domains written with a leading @ (the way a human types an allowlist) work
// the same as bare ones — a config typo should not be a silent lockout.
func TestAdminListDomainToleratesLeadingAt(t *testing.T) {
	list := AdminList{Domains: []string{"@team.example.org"}}
	if !list.Allows("coach@team.example.org", "team.example.org", true) {
		t.Error("domain entry written as @team.example.org should match hd team.example.org")
	}
}

func TestParseAdminList(t *testing.T) {
	got := ParseAdminList(" coach.one@example.com, coach.two@example.com\n\n", "team.example.org")
	if len(got.Emails) != 2 || got.Emails[0] != "coach.one@example.com" || got.Emails[1] != "coach.two@example.com" {
		t.Errorf("emails = %q", got.Emails)
	}
	if len(got.Domains) != 1 || got.Domains[0] != "team.example.org" {
		t.Errorf("domains = %q", got.Domains)
	}
	if !ParseAdminList("", " , ").Empty() {
		t.Error("blank variables must give an empty list, which allows nobody")
	}
}
