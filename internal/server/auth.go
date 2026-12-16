package server

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

// Role is what a passcode buys you. Shared passcodes, honor-system identity —
// this keeps the site off the open internet and splits what parents vs
// coaches can see; it is not per-person auth (that's the future Google
// sign-in slice).
type Role string

const (
	// RoleParent sees the roster without anyone's allergies or medical notes,
	// and claims and clears snack slots.
	RoleParent Role = "parent"
	// RoleCoach sees the whole roster and edits it.
	RoleCoach Role = "coach"
	// RoleAdmin is the only role no passcode can buy. It arrives exclusively
	// through Google sign-in against the allowlist (oidc.go), and carries a
	// real email rather than a shared secret.
	RoleAdmin Role = "admin"

	cookieName = "bb_code"
	// A season and change, in seconds.
	cookieMaxAge = 200 * 24 * 60 * 60
)

// canEditRoster: coaches manage their team, admins manage everything. Parents
// read a redacted copy. Kept as a method so a new role has one place to
// declare itself rather than N scattered equality checks.
func (r Role) canEditRoster() bool { return r == RoleCoach || r == RoleAdmin }

// seesMedical is the inverse of the parent redaction, stated positively.
func (r Role) seesMedical() bool { return r != RoleParent }

type passcodes struct {
	parent string
	coach  string
}

// role compares in constant time, so how long a wrong guess takes says
// nothing about how much of it was right.
func (p passcodes) role(code string) (Role, bool) {
	switch {
	case code == "":
		return "", false
	case same(code, p.coach):
		return RoleCoach, true
	case same(code, p.parent):
		return RoleParent, true
	}
	return "", false
}

func same(a, b string) bool { return b != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// requireRole authenticates every request except health and the two doors
// (passcode login, and the Google sign-in handshake — which cannot sit behind
// the gate it exists to bypass).
//
// Two credentials, checked in that order: an admin session cookie from Google
// sign-in, then the shared passcode on an HttpOnly cookie (set by /api/login)
// or an X-Passcode header (curl, tools). Admins therefore need no passcode at
// all, which is the entire point of the second door.
func requireRole(codes passcodes, g *googleAuth) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/healthz" || path == "/api/login" || strings.HasPrefix(path, "/api/auth/") {
			c.Next()
			return
		}
		if g != nil {
			if raw, err := c.Cookie(adminCookie); err == nil && raw != "" {
				if email := g.session(raw, time.Now()); email != "" {
					c.Set("role", RoleAdmin)
					c.Set("email", email)
					c.Next()
					return
				}
			}
		}
		code := c.GetHeader("X-Passcode")
		if code == "" {
			code, _ = c.Cookie(cookieName)
		}
		role, ok := codes.role(code)
		if !ok {
			// googleSignIn rides the 401 so the gate screen — which by
			// definition has no credential yet — can tell whether to offer
			// the admin door at all, instead of offering one that 503s.
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":        "passcode required",
				"googleSignIn": g != nil,
			})
			return
		}
		c.Set("role", role)
		c.Next()
	}
}

// emailOf is the signed-in admin's address, or "" for passcode roles.
func emailOf(c *gin.Context) string {
	if v, ok := c.Get("email"); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func roleOf(c *gin.Context) Role {
	if v, ok := c.Get("role"); ok {
		if r, ok := v.(Role); ok {
			return r
		}
	}
	return RoleParent // never reached behind requireRole; fail closed
}

// redactForParent strips per-player medical details. Parents still get
// nameless snack-safety notes via the snacks endpoint.
func redactForParent(r roster.Roster) roster.Roster {
	players := make([]roster.Player, len(r.Players))
	for i, p := range r.Players {
		p.Allergies = ""
		p.MedicalConditions = ""
		players[i] = p
	}
	r.Players = players
	return r
}

// safetyNotes derives the nameless allergy summary every role may see —
// snack safety is the whole point of the sign-up sheet.
func safetyNotes(r roster.Roster) []string {
	seen := map[string]bool{}
	var notes []string
	for _, p := range r.Players {
		a := strings.TrimSpace(p.Allergies)
		if a != "" && !seen[a] {
			seen[a] = true
			notes = append(notes, a)
		}
	}
	return notes
}
