package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	googleoauth "golang.org/x/oauth2/google"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

// stubAdmins stands in for the allowlist the api reads from its secret variables.
type stubAdmins struct {
	list roster.AdminList
	err  error
}

func (s stubAdmins) GetAdmins(context.Context) (roster.AdminList, error) { return s.list, s.err }

// testAuth builds a googleAuth with a fixed signing key and no OAuth client —
// enough to mint and check session cookies, which is what the gate does.
func testAuth() *googleAuth {
	return &googleAuth{
		key:    []byte("test-signing-key-not-a-real-secret"),
		admins: stubAdmins{list: roster.AdminList{Emails: []string{"admin@example.com"}}},
	}
}

// testOAuthConfig points at the real Google endpoint but with dummy
// credentials — enough to build the redirect URL, never used to exchange.
func testOAuthConfig() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     "test-client-id.apps.googleusercontent.com",
		ClientSecret: "test-secret",
		RedirectURL:  "https://app.example.com/api/auth/callback",
		Endpoint:     googleoauth.Endpoint,
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}
}

// signedIn returns a request carrying a valid admin session and NO passcode.
func signedIn(method, path, body string, g *googleAuth, email string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	r.AddCookie(&http.Cookie{Name: adminCookie, Value: g.sign(email, time.Now())})
	return r
}

// The headline behaviour: a Google-signed-in admin needs no passcode at all.
func TestAdminSessionNeedsNoPasscode(t *testing.T) {
	g := testAuth()
	srv := newRouter(&memStore{}, &memStore{}, Config{ParentCode: "parent-word", CoachCode: "coach-word"}, g)

	w := httptest.NewRecorder()
	srv.ServeHTTP(w, signedIn(http.MethodGet, "/api/me", "", g, "admin@example.com"))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/me as admin = %d, want 200 (body: %s)", w.Code, w.Body.String())
	}
	var body struct {
		Role  string `json:"role"`
		Email string `json:"email"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Role != string(RoleAdmin) {
		t.Errorf("role = %q, want %q", body.Role, RoleAdmin)
	}
	if body.Email != "admin@example.com" {
		t.Errorf("email = %q, want the signed-in address", body.Email)
	}
}

// Without the admin door wired up, nothing changes: no cookie, no entry.
func TestNoCredentialsStillRejected(t *testing.T) {
	srv := newRouter(&memStore{}, &memStore{}, Config{ParentCode: "parent-word", CoachCode: "coach-word"}, testAuth())
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/roster", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/roster with no credentials = %d, want 401", w.Code)
	}
}

func TestForgedAndExpiredAdminCookiesRejected(t *testing.T) {
	g := testAuth()
	srv := newRouter(&memStore{}, &memStore{}, Config{ParentCode: "parent-word", CoachCode: "coach-word"}, g)

	valid := g.sign("admin@example.com", time.Now())
	other := (&googleAuth{key: []byte("a different signing key entirely")}).sign("admin@example.com", time.Now())

	cases := []struct{ name, cookie string }{
		{"empty", ""},
		{"not a signed value", "just-some-text"},
		{"payload without signature", strings.Split(valid, ".")[0]},
		{"signature swapped for another key's", other},
		{"payload tampered, original signature kept", "eyJlbWFpbCI6ImV2aWxAZXhhbXBsZS5jb20iLCJleHAiOjk5OTk5OTk5OTl9." + strings.Split(valid, ".")[1]},
		{"expired", (&googleAuth{key: g.key}).sign("admin@example.com", time.Now().Add(-2*adminSessionTTL))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/roster", nil)
			r.AddCookie(&http.Cookie{Name: adminCookie, Value: tc.cookie})
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, r)
			if w.Code != http.StatusUnauthorized {
				t.Errorf("cookie %q got %d, want 401", tc.name, w.Code)
			}
		})
	}
}

// Admins are not parents: the medical fields the parent view strips must be
// present, and the roster PUT that coaches may do must succeed.
func TestAdminSeesMedicalAndMayEditRoster(t *testing.T) {
	st := &memStore{r: roster.Roster{
		Team: roster.Team{Name: "Team Blue"},
		Players: []roster.Player{{
			Name: "Sam", Allergies: "peanuts", MedicalConditions: "asthma",
		}},
	}}
	g := testAuth()
	srv := newRouter(st, st, Config{ParentCode: "parent-word", CoachCode: "coach-word"}, g)

	w := httptest.NewRecorder()
	srv.ServeHTTP(w, signedIn(http.MethodGet, "/api/roster", "", g, "admin@example.com"))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/roster as admin = %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "peanuts") || !strings.Contains(w.Body.String(), "asthma") {
		t.Errorf("admin roster should keep medical detail, got: %s", w.Body.String())
	}

	body := `{"team":{"name":"Team Blue"},"players":[{"name":"Sam"}]}`
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, signedIn(http.MethodPut, "/api/roster", body, g, "admin@example.com"))
	if w.Code != http.StatusOK {
		t.Fatalf("PUT /api/roster as admin = %d, want 200 (body: %s)", w.Code, w.Body.String())
	}
}

// The sign-in routes must sit OUTSIDE the passcode gate, or the door is
// behind the lock it exists to open. Unconfigured, they say so (503) rather
// than 401 or 404.
func TestAuthRoutesAreOutsideTheGate(t *testing.T) {
	srv := newRouter(&memStore{}, &memStore{}, Config{ParentCode: "parent-word", CoachCode: "coach-word"}, nil)
	for _, path := range []string{"/api/auth/login", "/api/auth/callback"} {
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code == http.StatusUnauthorized {
			t.Errorf("%s returned 401 — it is behind the passcode gate it must bypass", path)
		}
		if w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s = %d, want 503 when Google sign-in is unconfigured", path, w.Code)
		}
	}
}

// login redirects to Google and plants a state cookie for the callback to
// check back — CSRF protection on the handshake.
func TestLoginRedirectsWithStateCookie(t *testing.T) {
	g := testAuth()
	g.oauth = testOAuthConfig()
	srv := newRouter(&memStore{}, &memStore{}, Config{ParentCode: "parent-word", CoachCode: "coach-word"}, g)

	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/auth/login", nil))
	if w.Code != http.StatusFound {
		t.Fatalf("GET /api/auth/login = %d, want 302", w.Code)
	}
	loc := w.Header().Get("Location")
	if !strings.HasPrefix(loc, "https://accounts.google.com/") {
		t.Errorf("Location = %q, want Google", loc)
	}
	var state string
	for _, c := range w.Result().Cookies() {
		if c.Name == oauthStateName {
			state = c.Value
			if !c.HttpOnly {
				t.Error("state cookie must be HttpOnly")
			}
		}
	}
	if state == "" {
		t.Fatal("no state cookie was set")
	}
	if !strings.Contains(loc, "state="+state) {
		t.Errorf("redirect state does not match the cookie: %q vs %q", loc, state)
	}
}

// A callback whose state does not match the cookie is rejected before any
// token exchange happens.
func TestCallbackRejectsBadState(t *testing.T) {
	g := testAuth()
	g.oauth = testOAuthConfig()
	srv := newRouter(&memStore{}, &memStore{}, Config{ParentCode: "parent-word", CoachCode: "coach-word"}, g)

	for _, tc := range []struct{ name, cookie, query string }{
		{"no cookie", "", "abc"},
		{"mismatched", "abc", "def"},
		{"empty query", "abc", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/auth/callback?code=x&state="+tc.query, nil)
			if tc.cookie != "" {
				r.AddCookie(&http.Cookie{Name: oauthStateName, Value: tc.cookie})
			}
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, r)
			if w.Code != http.StatusBadRequest {
				t.Errorf("callback with %s = %d, want 400", tc.name, w.Code)
			}
		})
	}
}

// Signing out clears the admin session too, not just the passcode.
func TestLogoutClearsAdminCookie(t *testing.T) {
	g := testAuth()
	srv := newRouter(&memStore{}, &memStore{}, Config{ParentCode: "parent-word", CoachCode: "coach-word"}, g)

	w := httptest.NewRecorder()
	srv.ServeHTTP(w, signedIn(http.MethodPost, "/api/logout", "", g, "admin@example.com"))
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/logout = %d", w.Code)
	}
	var cleared bool
	for _, c := range w.Result().Cookies() {
		if c.Name == adminCookie && c.Value == "" && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Error("logout did not clear the admin session cookie")
	}
}
