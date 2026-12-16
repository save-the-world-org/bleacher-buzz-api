package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

type memStore struct {
	r roster.Roster
	b roster.SnackBoard
}

func (m *memStore) Get(context.Context) (roster.Roster, error) { return m.r, nil }
func (m *memStore) Put(_ context.Context, r roster.Roster) (roster.Roster, error) {
	m.r = r
	return r, nil
}
func (m *memStore) GetSnacks(context.Context) (roster.SnackBoard, error) {
	if m.b.Signups == nil {
		m.b.Signups = map[string]roster.SnackSignup{}
	}
	return m.b, nil
}
func (m *memStore) ClaimSnackSlot(_ context.Context, date string, s roster.SnackSignup) (roster.SnackBoard, error) {
	if m.b.Signups == nil {
		m.b.Signups = map[string]roster.SnackSignup{}
	}
	m.b.Signups[date] = s
	return m.b, nil
}
func (m *memStore) ClearSnackSlot(_ context.Context, date string) (roster.SnackBoard, error) {
	delete(m.b.Signups, date)
	return m.b, nil
}

// coachReq builds a request pre-authenticated as coach via X-Passcode.
func coachReq(method, path string, body *strings.Reader) *http.Request {
	var req *http.Request
	if body == nil {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, body)
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-Passcode", "coach-word")
	return req
}

func TestRosterRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	st := &memStore{r: roster.Roster{Players: []roster.Player{}}}
	srv := New(st, st, Config{ParentCode: "parent-word", CoachCode: "coach-word"})

	// GET before any write returns the empty roster.
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, coachReq(http.MethodGet, "/api/roster", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET status = %d, body %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"players":[]`) {
		t.Fatalf("expected empty players array, got %s", w.Body.String())
	}

	// PUT a roster.
	body := `{"team":{"name":"Thunderbolts","sport":"soccer"},"players":[{"name":"Sam","number":7}]}`
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, coachReq(http.MethodPut, "/api/roster", strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, body %s", w.Code, w.Body.String())
	}

	// GET reflects the write.
	w = httptest.NewRecorder()
	srv.ServeHTTP(w, coachReq(http.MethodGet, "/api/roster", nil))
	if !strings.Contains(w.Body.String(), "Thunderbolts") {
		t.Fatalf("expected saved roster, got %s", w.Body.String())
	}
}

func TestSnackRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	st := &memStore{r: roster.Roster{
		Team:    roster.Team{Name: "Team Blue"},
		Players: []roster.Player{{Name: "Morgan Sample"}},
	}}
	srv := New(st, st, Config{ParentCode: "parent-word", CoachCode: "coach-word"})

	do := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		var r *strings.Reader
		if body != "" {
			r = strings.NewReader(body)
		}
		srv.ServeHTTP(w, coachReq(method, path, r))
		return w
	}

	// Empty board serves as {} not null.
	if w := do(http.MethodGet, "/api/snacks", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"signups":{}`) {
		t.Fatalf("GET empty board: %d %s", w.Code, w.Body.String())
	}

	// Claim by a roster family works and echoes the board.
	w := do(http.MethodPut, "/api/snacks/2026-09-08", `{"family":"Morgan Sample","note":"orange slices"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "orange slices") {
		t.Fatalf("claim: %d %s", w.Code, w.Body.String())
	}

	// Rejections: bad date, unknown family, missing family.
	for name, tc := range map[string]struct{ method, path, body string }{
		"bad date":       {http.MethodPut, "/api/snacks/next-tuesday", `{"family":"Morgan Sample"}`},
		"unknown family": {http.MethodPut, "/api/snacks/2026-09-15", `{"family":"Nobody Here"}`},
		"missing family": {http.MethodPut, "/api/snacks/2026-09-15", `{"note":"chips"}`},
		"bad delete":     {http.MethodDelete, "/api/snacks/whenever", ""},
	} {
		if w := do(tc.method, tc.path, tc.body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", name, w.Code)
		}
	}

	// Clear opens the slot back up.
	if w := do(http.MethodDelete, "/api/snacks/2026-09-08", ""); w.Code != http.StatusOK || strings.Contains(w.Body.String(), "Sample") {
		t.Fatalf("clear: %d %s", w.Code, w.Body.String())
	}
}

func TestCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	srv := New(&memStore{}, &memStore{}, Config{AllowedOrigin: "http://localhost:3000", ParentCode: "parent-word", CoachCode: "coach-word"})

	// Preflight from the allowed origin gets the CORS grant.
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/roster", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Fatalf("preflight: status %d, headers %v", w.Code, w.Header())
	}
	if methods := w.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(methods, "DELETE") {
		t.Fatalf("DELETE missing from allowed methods: %q (clearing snack slots preflights it)", methods)
	}

	// A different origin gets nothing.
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/roster", nil)
	req.Header.Set("Origin", "https://evil.example")
	srv.ServeHTTP(w, req)
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unexpected CORS grant for unknown origin")
	}
}

func TestPutRejectsInvalidRoster(t *testing.T) {
	gin.SetMode(gin.TestMode)
	srv := New(&memStore{}, &memStore{}, Config{ParentCode: "parent-word", CoachCode: "coach-word"})

	for name, body := range map[string]string{
		"no team name":   `{"team":{},"players":[]}`,
		"unnamed player": `{"team":{"name":"T"},"players":[{"number":9}]}`,
		"not json":       `{oops`,
	} {
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, coachReq(http.MethodPut, "/api/roster", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, w.Code)
		}
	}
}

func TestPasscodeRoles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	st := &memStore{r: roster.Roster{
		Team: roster.Team{Name: "Team Blue"},
		Players: []roster.Player{
			{Name: "Avery Sample", Allergies: "Tree nuts, anaphylaxis", EmergencyContact: &roster.Contact{Name: "Pat Sample", Home: "(555) 010-0142"}},
			{Name: "Jordan Sample"},
		},
	}}
	srv := New(st, st, Config{ParentCode: "parent-word", CoachCode: "coach-word"})

	do := func(method, path, passcode, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		var req *http.Request
		if body == "" {
			req = httptest.NewRequest(method, path, nil)
		} else {
			req = httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
		}
		if passcode != "" {
			req.Header.Set("X-Passcode", passcode)
		}
		srv.ServeHTTP(w, req)
		return w
	}

	// No passcode → 401 everywhere except health and login.
	if w := do(http.MethodGet, "/api/roster", "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated roster: %d", w.Code)
	}
	if w := do(http.MethodGet, "/healthz", "", ""); w.Code != http.StatusOK {
		t.Fatalf("healthz should be open: %d", w.Code)
	}

	// Login: right and wrong words; cookie set on success.
	w := do(http.MethodPost, "/api/login", "", `{"passcode":"coach-word"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "coach") {
		t.Fatalf("coach login: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Header().Get("Set-Cookie"), "bb_code=coach-word") {
		t.Fatalf("login should set cookie, got %q", w.Header().Get("Set-Cookie"))
	}
	if w := do(http.MethodPost, "/api/login", "", `{"passcode":"wrong"}`); w.Code != http.StatusUnauthorized {
		t.Fatalf("bad login: %d", w.Code)
	}

	// Roles from /api/me.
	if w := do(http.MethodGet, "/api/me", "parent-word", ""); !strings.Contains(w.Body.String(), "parent") {
		t.Fatalf("me as parent: %s", w.Body.String())
	}

	// Parent roster is redacted but keeps emergency contacts.
	w = do(http.MethodGet, "/api/roster", "parent-word", "")
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "anaphylaxis") || strings.Contains(w.Body.String(), "allergies") {
		t.Fatalf("parent roster leaked medical info: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "(555) 010-0142") {
		t.Fatal("parent roster should keep emergency contact phone")
	}

	// Coach sees everything.
	if w := do(http.MethodGet, "/api/roster", "coach-word", ""); !strings.Contains(w.Body.String(), "anaphylaxis") {
		t.Fatal("coach roster missing allergies")
	}

	// Parent cannot edit the roster, but can claim snacks.
	if w := do(http.MethodPut, "/api/roster", "parent-word", `{"team":{"name":"X"},"players":[]}`); w.Code != http.StatusForbidden {
		t.Fatalf("parent roster PUT: %d, want 403", w.Code)
	}
	if w := do(http.MethodPut, "/api/snacks/2026-09-08", "parent-word", `{"family":"Jordan Sample"}`); w.Code != http.StatusOK {
		t.Fatalf("parent snack claim: %d %s", w.Code, w.Body.String())
	} else if !strings.Contains(w.Body.String(), "Tree nuts, anaphylaxis") {
		t.Fatalf("claim response must carry safetyNotes: %s", w.Body.String())
	}

	// Snacks carry the nameless safety notes for every role.
	w = do(http.MethodGet, "/api/snacks", "parent-word", "")
	if !strings.Contains(w.Body.String(), "Tree nuts, anaphylaxis") || strings.Contains(w.Body.String(), "Avery") {
		t.Fatalf("safety notes wrong (must be nameless): %s", w.Body.String())
	}
}
