// Command bleacher-buzz-api is Bleacher Buzz's api: one team's roster, its
// snack sign-ups and the passcode roles, over HTTP, with its data kept as JSON
// files in DATA_DIR (internal/store).
//
// It refuses to start on a bad configuration, naming the variable and never a
// value: no passcodes, passcodes that are short or the same, or no writable
// DATA_DIR. The code is public, so there are no default passcodes; each
// environment sets its own as secret variables.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
	"github.com/save-the-world-org/bleacher-buzz-api/internal/server"
	"github.com/save-the-world-org/bleacher-buzz-api/internal/store"
)

// minPasscode is the shortest passcode the api accepts: a shared word typed on
// a phone, but not one a stranger guesses.
const minPasscode = 8

type config struct {
	port    string
	dataDir string
	server  server.Config
	admins  roster.AdminList
	// sampleRoster starts a volume with no roster on the invented sample team
	// (SAMPLE_ROSTER, on unless set to off).
	sampleRoster bool
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	if err := store.CheckDir(cfg.dataDir); err != nil {
		return err
	}
	if cfg.sampleRoster {
		seeded, err := store.SeedRoster(cfg.dataDir)
		if err != nil {
			return fmt.Errorf("start the sample roster: %w", err)
		}
		if seeded {
			log.Printf("no roster in %s: started it with the invented sample team (SAMPLE_ROSTER=off starts empty)", cfg.dataDir)
		}
	}
	setMemoryLimit(os.Getenv("MEMORY_LIMIT"))
	// Gin's debug mode prints its route table and warnings at every start:
	// release mode unless GIN_MODE asks for another.
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	sc := cfg.server
	sc.Admins = store.NewAdmins(cfg.admins)
	srv := server.New(store.NewRosters(cfg.dataDir), store.NewSnacks(cfg.dataDir), sc)
	if sc.Google.ClientID != "" && cfg.admins.Empty() {
		log.Print("auth: ADMIN_EMAILS and ADMIN_DOMAINS are empty, so Google sign-in admits nobody")
	}
	log.Printf("bleacher-buzz-api listening on :%s, data in %s", cfg.port, cfg.dataDir)
	return srv.Run(":" + cfg.port)
}

// loadConfig reads the configuration from getenv, refusing a bad one with an
// error that names the variable and never its value.
func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		port:    getenv("PORT"),
		dataDir: getenv("DATA_DIR"),
		server: server.Config{
			AllowedOrigin: getenv("CORS_ALLOWED_ORIGIN"),
			ParentCode:    getenv("PARENT_PASSCODE"),
			CoachCode:     getenv("COACH_PASSCODE"),
			Google: server.GoogleConfig{
				ClientID:      getenv("GOOGLE_CLIENT_ID"),
				ClientSecret:  getenv("GOOGLE_CLIENT_SECRET"),
				RedirectURL:   getenv("OAUTH_REDIRECT_URL"),
				SessionSecret: getenv("SESSION_SECRET"),
			},
		},
		admins: roster.ParseAdminList(getenv("ADMIN_EMAILS"), getenv("ADMIN_DOMAINS")),
	}
	if cfg.port == "" {
		cfg.port = "8080"
	}
	switch getenv("SAMPLE_ROSTER") {
	case "", "on":
		cfg.sampleRoster = true
	case "off":
	default:
		return config{}, errors.New("SAMPLE_ROSTER must be on or off: on (the default) starts a volume with no roster on the invented sample team")
	}
	if cfg.dataDir == "" {
		return config{}, errors.New("DATA_DIR is not set: name the directory the api keeps its data in (its volume, /data in an environment)")
	}
	for _, v := range []struct{ name, value string }{
		{"PARENT_PASSCODE", cfg.server.ParentCode},
		{"COACH_PASSCODE", cfg.server.CoachCode},
	} {
		if v.value == "" {
			return config{}, fmt.Errorf("%s is not set: the api has no default passcodes, so set one for this environment", v.name)
		}
		if len([]rune(v.value)) < minPasscode {
			return config{}, fmt.Errorf("%s is shorter than %d characters", v.name, minPasscode)
		}
	}
	if cfg.server.ParentCode == cfg.server.CoachCode {
		return config{}, errors.New("PARENT_PASSCODE and COACH_PASSCODE are the same: a parent would sign in as a coach and see every child's medical notes")
	}
	g := cfg.server.Google
	if g.ClientID != "" && (g.ClientSecret == "" || g.RedirectURL == "" || g.SessionSecret == "") {
		return config{}, errors.New("GOOGLE_CLIENT_ID is set without GOOGLE_CLIENT_SECRET, OAUTH_REDIRECT_URL and SESSION_SECRET: set all four for Google sign-in, or none")
	}
	return cfg, nil
}

// setMemoryLimit sets the runtime's soft memory limit to 90 percent of the
// container's (MEMORY_LIMIT, in bytes, which the chart passes), so the garbage
// collector runs before the kernel kills the pod. GOMEMLIMIT, when set, wins.
func setMemoryLimit(limit string) {
	if os.Getenv("GOMEMLIMIT") != "" {
		return
	}
	n, err := strconv.ParseInt(limit, 10, 64)
	if err != nil || n <= 0 {
		return
	}
	debug.SetMemoryLimit(n / 10 * 9)
}
