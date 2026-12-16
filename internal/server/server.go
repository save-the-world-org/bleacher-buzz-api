// Package server wires the HTTP routes.
package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

// RosterStore and SnackStore are separate because their files are separate:
// one dataset per file, so a Saturday of snack claims can never conflict with
// a coach editing the roster. Two interfaces rather than one
// fat store keeps that split visible at the call site instead of implied.
type RosterStore interface {
	Get(ctx context.Context) (roster.Roster, error)
	Put(ctx context.Context, r roster.Roster) (roster.Roster, error)
}

// SnackStore keeps the snack sign-up board.
type SnackStore interface {
	GetSnacks(ctx context.Context) (roster.SnackBoard, error)
	ClaimSnackSlot(ctx context.Context, date string, signup roster.SnackSignup) (roster.SnackBoard, error)
	ClearSnackSlot(ctx context.Context, date string) (roster.SnackBoard, error)
}

// Config is everything New needs. A struct rather than a seventh positional
// string, so a misordered call is a compile error instead of a passcode
// silently becoming a client secret.
type Config struct {
	// AllowedOrigin enables CORS for exactly that origin (local dev, where
	// the web app runs on another port); empty disables CORS entirely — in an
	// environment the browser only ever talks to the web app, which proxies.
	AllowedOrigin string
	// ParentCode and CoachCode gate every data route (see auth.go).
	ParentCode string
	CoachCode  string
	// Google, with Admins, adds the admin door. Zero value leaves the app
	// exactly as it was: passcodes only.
	Google GoogleConfig
	Admins AdminSource
}

// New returns the api's routes over its two stores. Google sign-in for admins
// is on when cfg.Admins is set and cfg.Google is complete; otherwise its routes
// answer 503.
func New(st RosterStore, snacks SnackStore, cfg Config) *gin.Engine {
	var google *googleAuth
	if cfg.Admins != nil {
		google = newGoogleAuth(context.Background(), cfg.Google, cfg.Admins)
	}
	return newRouter(st, snacks, cfg, google)
}

// newRouter is New with the Google client already built. The split exists so
// tests can exercise admin-authenticated routes without newGoogleAuth's live
// OIDC discovery call to accounts.google.com.
func newRouter(st RosterStore, snacks SnackStore, cfg Config, google *googleAuth) *gin.Engine {
	r := gin.New()
	// No proxy is trusted to name the client: the web app's proxy forwards no
	// X-Forwarded-For, and the api decides nothing by address, so the address
	// in the request log is the connection's own.
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.Logger(), gin.Recovery())
	if cfg.AllowedOrigin != "" {
		r.Use(cors(cfg.AllowedOrigin))
	}

	codes := passcodes{parent: cfg.ParentCode, coach: cfg.CoachCode}
	r.Use(requireRole(codes, google))

	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	// The Google handshake. Both routes are outside the gate (see
	// requireRole) — a sign-in door behind the lock it opens is no door.
	// Absent a configured client they 503 rather than 404, so the UI can tell
	// "not set up" from "wrong URL".
	r.GET("/api/auth/login", func(c *gin.Context) {
		if google == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "google sign-in is not configured"})
			return
		}
		google.login(c)
	})
	r.GET("/api/auth/callback", func(c *gin.Context) {
		if google == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "google sign-in is not configured"})
			return
		}
		google.callback(c)
	})

	r.POST("/api/login", func(c *gin.Context) {
		var body struct {
			Passcode string `json:"passcode"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
			return
		}
		role, ok := codes.role(strings.TrimSpace(body.Passcode))
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "that's not the magic word"})
			return
		}
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(cookieName, strings.TrimSpace(body.Passcode), cookieMaxAge, "/", "", secureCookies(c), true)
		c.JSON(http.StatusOK, gin.H{"role": role})
	})

	// Clears BOTH doors: someone who signed in with Google and also holds a
	// passcode cookie expects one "sign out" to mean signed out.
	r.POST("/api/logout", func(c *gin.Context) {
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(cookieName, "", -1, "/", "", secureCookies(c), true)
		c.SetCookie(adminCookie, "", -1, "/", "", secureCookies(c), true)
		c.JSON(http.StatusOK, gin.H{"role": nil})
	})

	r.GET("/api/me", func(c *gin.Context) {
		body := gin.H{"role": roleOf(c), "googleSignIn": google != nil}
		if email := emailOf(c); email != "" {
			body["email"] = email
		}
		c.JSON(http.StatusOK, body)
	})

	r.GET("/api/roster", func(c *gin.Context) {
		ros, err := st.Get(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if !roleOf(c).seesMedical() {
			ros = redactForParent(ros)
		}
		c.JSON(http.StatusOK, ros)
	})

	r.PUT("/api/roster", func(c *gin.Context) {
		if !roleOf(c).canEditRoster() {
			c.JSON(http.StatusForbidden, gin.H{"error": "roster editing is for coaches and admins"})
			return
		}
		var ros roster.Roster
		if err := c.ShouldBindJSON(&ros); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
			return
		}
		if err := ros.Validate(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		saved, err := st.Put(c.Request.Context(), ros)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, saved)
	})

	// The allergy safety notes ride EVERY snack response — reads and writes —
	// so no client state transition can ever drop them.
	attachSafety := func(c *gin.Context, board roster.SnackBoard) roster.SnackBoard {
		if ros, err := st.Get(c.Request.Context()); err == nil {
			board.SafetyNotes = safetyNotes(ros)
		}
		return board
	}

	r.GET("/api/snacks", func(c *gin.Context) {
		board, err := snacks.GetSnacks(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, attachSafety(c, board))
	})

	r.PUT("/api/snacks/:date", func(c *gin.Context) {
		date, ok := snackDate(c)
		if !ok {
			return
		}
		var signup roster.SnackSignup
		if err := c.ShouldBindJSON(&signup); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON: " + err.Error()})
			return
		}
		signup.Family = strings.TrimSpace(signup.Family)
		if signup.Family == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "family is required"})
			return
		}
		ros, err := st.Get(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		onRoster := false
		for _, p := range ros.Players {
			if p.Name == signup.Family {
				onRoster = true
				break
			}
		}
		if !onRoster {
			c.JSON(http.StatusBadRequest, gin.H{"error": "family " + signup.Family + " is not on the roster"})
			return
		}
		board, err := snacks.ClaimSnackSlot(c.Request.Context(), date, signup)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, attachSafety(c, board))
	})

	r.DELETE("/api/snacks/:date", func(c *gin.Context) {
		date, ok := snackDate(c)
		if !ok {
			return
		}
		board, err := snacks.ClearSnackSlot(c.Request.Context(), date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, attachSafety(c, board))
	})

	return r
}

// snackDate validates the :date path param (YYYY-MM-DD), writing a 400 and
// returning ok=false otherwise.
func snackDate(c *gin.Context) (string, bool) {
	date := c.Param("date")
	if _, err := time.Parse("2006-01-02", date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date must be YYYY-MM-DD"})
		return "", false
	}
	return date, true
}

func cors(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Origin") != origin {
			c.Next()
			return
		}
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Vary", "Origin")
		if c.Request.Method == http.MethodOptions {
			// POST matters: /api/login and /api/logout are POSTs, and a JSON
			// body makes them preflighted. Without it the dev origin can
			// authenticate with curl but never from a browser (golden rule 8).
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type")
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
