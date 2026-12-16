package server

// Google sign-in: a second door into the same building.
//
// The passcode gate stays the default for parents and coaches — shared codes,
// honour-system identity. This door carries a real identity instead, so it
// needs no passcode at all, and it is the only way to become RoleAdmin.
//
// WHO is an admin is not decided here. That list comes from the api's secret
// variables ADMIN_EMAILS and ADMIN_DOMAINS and is read on every sign-in, so it
// changes with the secret and never with a release. See roster.AdminList.
//
// Sessions are signed cookies, not server-side records: a session table on
// the data volume would be a write per request on a single replica. The
// cookie carries the email and an expiry, HMAC'd with SESSION_SECRET; nothing
// to store, nothing to garbage-collect.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	googleoauth "golang.org/x/oauth2/google"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

const (
	adminCookie     = "bb_admin"
	oauthStateName  = "bb_oauth_state"
	adminSessionTTL = 30 * 24 * time.Hour
	oauthStateTTL   = 10 * time.Minute
)

// GoogleConfig is the client half of the admin door — credentials and where
// Google sends the browser back. Deliberately NOT the allowlist. Zero value
// disables the door, and every other route behaves exactly as before.
type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	// SessionSecret signs admin cookies. Empty => a random key per process,
	// so admin sessions do not survive a restart or redeploy.
	SessionSecret string
}

type googleAuth struct {
	oauth    *oauth2.Config
	verifier *oidc.IDTokenVerifier
	admins   AdminSource
	key      []byte
}

// AdminSource is where the allowlist is read from — store.Admins, built from
// the secret variables, in an environment; a stub in tests.
type AdminSource interface {
	GetAdmins(ctx context.Context) (roster.AdminList, error)
}

// newGoogleAuth returns nil when Google sign-in is not configured — callers
// treat nil as "the admin door does not exist" and the passcode gate is
// untouched. OIDC discovery is best-effort for the same reason: a network
// blip at boot must not take roster and snacks down with it.
func newGoogleAuth(ctx context.Context, cfg GoogleConfig, admins AdminSource) *googleAuth {
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		log.Print("auth: Google client not configured; admin sign-in disabled (passcodes unaffected)")
		return nil
	}
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		log.Printf("auth: OIDC discovery failed, admin sign-in disabled: %v", err)
		return nil
	}
	if list, err := admins.GetAdmins(ctx); err != nil {
		log.Printf("auth: could not read the admin allowlist at startup: %v", err)
	} else if list.Empty() {
		// Loud, because it is indistinguishable from a misconfiguration and
		// the symptom is "my Google sign-in gets 403 and I don't know why".
		log.Printf("auth: admin allowlist is EMPTY — every Google sign-in will be rejected until %q has entries", "admins.json")
	}

	key := []byte(cfg.SessionSecret)
	if len(key) == 0 {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			log.Printf("auth: could not generate a session key, admin sign-in disabled: %v", err)
			return nil
		}
		log.Print("auth: SESSION_SECRET is unset — using a random per-process key; every restart or redeploy signs admins out")
	}

	return &googleAuth{
		oauth: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     googleoauth.Endpoint,
			Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		admins:   admins,
		key:      key,
	}
}

// idClaims is the subset of the Google ID token we make decisions on. Every
// field here is asserted by Google and signature-checked, never user input.
type idClaims struct {
	Email    string `json:"email"`
	Verified bool   `json:"email_verified"`
	HD       string `json:"hd"`
	Name     string `json:"name"`
}

// --- session cookie -------------------------------------------------------

type adminSession struct {
	Email string `json:"email"`
	Exp   int64  `json:"exp"`
}

func (g *googleAuth) sign(email string, now time.Time) string {
	payload, _ := json.Marshal(adminSession{Email: email, Exp: now.Add(adminSessionTTL).Unix()})
	b := base64.RawURLEncoding.EncodeToString(payload)
	return b + "." + base64.RawURLEncoding.EncodeToString(g.mac(b))
}

// session returns the signed-in admin's email, or "" for anything that is not
// a currently-valid cookie this process signed.
func (g *googleAuth) session(raw string, now time.Time) string {
	b, sig, ok := strings.Cut(raw, ".")
	if !ok {
		return ""
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, g.mac(b)) {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(b)
	if err != nil {
		return ""
	}
	var s adminSession
	if err := json.Unmarshal(payload, &s); err != nil || s.Email == "" {
		return ""
	}
	if now.Unix() >= s.Exp {
		return ""
	}
	return s.Email
}

func (g *googleAuth) mac(b string) []byte {
	m := hmac.New(sha256.New, g.key)
	m.Write([]byte(b))
	return m.Sum(nil)
}

// --- handlers -------------------------------------------------------------

// login sends the browser to Google with a random state cookie the callback
// checks back. SameSite=Lax on purpose: the callback is a top-level GET
// navigation from Google, which Lax allows and Strict would silently eat.
func (g *googleAuth) login(c *gin.Context) {
	state := randomToken()
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(oauthStateName, state, int(oauthStateTTL.Seconds()), "/", "", secureCookies(c), true)
	c.Redirect(http.StatusFound, g.oauth.AuthCodeURL(state))
}

func (g *googleAuth) callback(c *gin.Context) {
	state, err := c.Cookie(oauthStateName)
	if err != nil || state == "" || c.Query("state") != state {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid oauth state"})
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(oauthStateName, "", -1, "/", "", secureCookies(c), true)

	ctx := c.Request.Context()
	tok, err := g.oauth.Exchange(ctx, c.Query("code"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "token exchange failed"})
		return
	}
	rawID, ok := tok.Extra("id_token").(string)
	if !ok {
		c.JSON(http.StatusBadGateway, gin.H{"error": "no id_token in response"})
		return
	}
	idToken, err := g.verifier.Verify(ctx, rawID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "id token verification failed"})
		return
	}
	var cl idClaims
	if err := idToken.Claims(&cl); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read claims"})
		return
	}

	// Read the allowlist per sign-in, never cached here. A read failure
	// denies: a source that cannot answer must not become an open door.
	list, err := g.admins.GetAdmins(ctx)
	if err != nil {
		log.Printf("auth: allowlist unreadable, denying sign-in for %q: %v", cl.Email, err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "could not read the admin list"})
		return
	}
	if !list.Allows(cl.Email, cl.HD, cl.Verified) {
		// Authenticated, not authorised. Naming the account lets the human
		// tell "wrong Google profile" from "not on the list"; it is their own
		// address, so this leaks nothing they did not just type.
		log.Printf("auth: rejected admin sign-in for %q (hd=%q verified=%v)", cl.Email, cl.HD, cl.Verified)
		c.JSON(http.StatusForbidden, gin.H{"error": "that Google account is not an admin here: " + cl.Email})
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(adminCookie, g.sign(cl.Email, time.Now()), int(adminSessionTTL.Seconds()), "/", "", secureCookies(c), true)
	log.Printf("auth: admin sign-in for %q", cl.Email)
	c.Redirect(http.StatusFound, "/")
}

func randomToken() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		// Never silently fall back to a guessable state value.
		panic("crypto/rand unavailable: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// secureCookies marks cookies Secure whenever the request arrived over TLS.
// Behind the ingress the app is HTTPS-only; local dev over plain HTTP would
// otherwise have its cookies dropped by the browser.
func secureCookies(c *gin.Context) bool {
	return c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
}
