// Package roster defines the domain types for a team roster. The shape
// anticipates the full rec-league model (league → sport → season → team →
// players) so the stored JSON survives that growth without a migration.
package roster

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Roster is the full state of one team's roster — currently the entire
// state of the app, kept as JSON in a file on the api's volume.
type Roster struct {
	Team      Team      `json:"team"`
	Players   []Player  `json:"players"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Team is who the roster belongs to: the team, its league and season, and its
// coaches, as a coach keeps them.
type Team struct {
	League   string  `json:"league,omitempty"`
	Sport    string  `json:"sport,omitempty"`
	Season   string  `json:"season,omitempty"`
	Name     string  `json:"name"`
	Division string  `json:"division,omitempty"`
	Schedule string  `json:"schedule,omitempty"`
	Venue    string  `json:"venue,omitempty"`
	Coaches  []Coach `json:"coaches,omitempty"`
	// CalendarURL is the league's Google Calendar, as its embed address
	// (https://calendar.google.com/calendar/embed?...): the schedule's
	// Calendar view shows it, and without one there is no Calendar view. It is
	// the team's data, set by a coach, so no team's calendar is in the code.
	CalendarURL string `json:"calendarUrl,omitempty"`
}

// Coach is a team contact. Historical rosters stored coaches as plain name
// strings; UnmarshalJSON accepts both forms so stored state needs no
// migration — responses always carry the object form.
type Coach struct {
	Name  string `json:"name"`
	Phone string `json:"phone,omitempty"`
	Email string `json:"email,omitempty"`
}

// UnmarshalJSON reads a coach in either form: the object, or a plain name.
func (c *Coach) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		var name string
		if err := json.Unmarshal(b, &name); err != nil {
			return err
		}
		c.Name = name
		return nil
	}
	type coachAlias Coach
	var a coachAlias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*c = Coach(a)
	return nil
}

// Contact is someone to reach about a player — for youth teams, the
// emergency contact from the rec-league registration sheet.
type Contact struct {
	Name string `json:"name"`
	Home string `json:"home,omitempty"`
	Cell string `json:"cell,omitempty"`
}

// Player is one child on the roster. Allergies and MedicalConditions are for
// coaches and admins: a parent's roster comes without them (internal/server).
type Player struct {
	Name              string   `json:"name"`
	Number            int      `json:"number,omitempty"`
	Position          string   `json:"position,omitempty"`
	Avatar            string   `json:"avatar,omitempty"`
	UniformSize       string   `json:"uniformSize,omitempty"`
	GuardianEmail     string   `json:"guardianEmail,omitempty"`
	EmergencyContact  *Contact `json:"emergencyContact,omitempty"`
	Allergies         string   `json:"allergies,omitempty"`
	MedicalConditions string   `json:"medicalConditions,omitempty"`
}

// IsCalendarEmbed reports whether u is a Google Calendar embed address: the
// only page the schedule frames, so a stored roster can never point the
// frame anywhere else.
func IsCalendarEmbed(u string) bool {
	p, err := url.Parse(u)
	return err == nil && p.Scheme == "https" && p.Host == "calendar.google.com" && p.User == nil &&
		strings.HasPrefix(p.Path, "/calendar/embed")
}

// Validate reports why r is not storable, or nil if it is.
func (r Roster) Validate() error {
	if strings.TrimSpace(r.Team.Name) == "" {
		return errors.New("team.name is required")
	}
	if u := strings.TrimSpace(r.Team.CalendarURL); u != "" && !IsCalendarEmbed(u) {
		return errors.New("team.calendarUrl must be a Google Calendar embed address, one that starts https://calendar.google.com/calendar/embed")
	}
	for i, p := range r.Players {
		if strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("players[%d].name is required", i)
		}
	}
	return nil
}
