package roster

import (
	"strings"
	"time"
)

// AdminList is the Google sign-in allowlist. It comes from the api's secret
// variables ADMIN_EMAILS and ADMIN_DOMAINS (ParseAdminList), never from the
// data volume or a constant: the api can write everything on its volume, and
// who may administer the team must be something the app cannot change about
// itself. Nothing about who can administer a team is baked into an image.
//
// An empty list allows nobody. That is the intended failure mode: a working
// OAuth client with no allowlist would otherwise mean every Google account on
// earth can edit a children's roster.
type AdminList struct {
	// Emails are exact addresses, compared case-insensitively.
	Emails []string `json:"emails"`
	// Domains are Google Workspace domains ("team.example.org"), matched
	// against the ID token's hd claim. See Allows for why that is not the
	// same as matching the end of the email address.
	Domains   []string  `json:"domains,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
}

// Allows decides whether a Google identity is an admin.
//
// hostedDomain is the ID token's `hd` claim and emailVerified its
// `email_verified` claim — both asserted by Google, not by the user.
//
// The subtle part, and the reason domains are not a suffix check on email:
// anyone can create a Google Account against an arbitrary email address, so an
// address ending in "@team.example.org" only proves someone could read one
// message sent there once — it says nothing about the domain. The hd claim is
// different: Google issues it only for accounts it hosts under a Workspace
// domain whose ownership was verified through DNS. So domains match hd, exact
// entries match email, and an unverified email is never enough for either.
func (a AdminList) Allows(email, hostedDomain string, emailVerified bool) bool {
	if !emailVerified {
		return false
	}
	if e := norm(email); e != "" {
		for _, allowed := range a.Emails {
			if norm(allowed) == e {
				return true
			}
		}
	}
	if hd := norm(hostedDomain); hd != "" {
		for _, allowed := range a.Domains {
			if strings.TrimPrefix(norm(allowed), "@") == hd {
				return true
			}
		}
	}
	return false
}

// Empty reports whether the list can never allow anyone — worth logging loudly
// at startup, since it is indistinguishable from a misconfiguration.
func (a AdminList) Empty() bool { return len(a.Emails) == 0 && len(a.Domains) == 0 }

func norm(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// ParseAdminList builds the allowlist from ADMIN_EMAILS and ADMIN_DOMAINS:
// each a list separated by commas, spaces or new lines, blanks dropped.
func ParseAdminList(emails, domains string) AdminList {
	return AdminList{Emails: fields(emails), Domains: fields(domains)}
}

func fields(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' || r == '\r' })
}
