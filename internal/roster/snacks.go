package roster

import "time"

// SnackBoard maps event dates (YYYY-MM-DD) to the family bringing snacks.
// It lives in its own file so parent signups — the app's first
// concurrent writers — never race the whole-document roster PUT.
type SnackBoard struct {
	Signups   map[string]SnackSignup `json:"signups"`
	UpdatedAt time.Time              `json:"updatedAt"`
	// SafetyNotes is response-only: the server attaches the team's nameless
	// allergy summary so every role can pick safe snacks. Never persisted.
	SafetyNotes []string `json:"safetyNotes,omitempty"`
}

// SnackSignup names the family on duty (by roster player name), with an
// optional note like "orange slices + juice boxes".
type SnackSignup struct {
	Family string `json:"family"`
	Note   string `json:"note,omitempty"`
}
