package main

import (
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func good() map[string]string {
	return map[string]string{
		"DATA_DIR":        "/data",
		"PARENT_PASSCODE": "parent-word",
		"COACH_PASSCODE":  "coach-word",
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := loadConfig(env(good()))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.port != "8080" || cfg.dataDir != "/data" || cfg.server.Google.ClientID != "" || !cfg.admins.Empty() ||
		!cfg.sampleRoster {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadConfigSampleRoster(t *testing.T) {
	for value, want := range map[string]bool{"": true, "on": true, "off": false} {
		m := good()
		m["SAMPLE_ROSTER"] = value
		cfg, err := loadConfig(env(m))
		if err != nil {
			t.Fatalf("SAMPLE_ROSTER=%q: %v", value, err)
		}
		if cfg.sampleRoster != want {
			t.Errorf("SAMPLE_ROSTER=%q: sampleRoster = %v, want %v", value, cfg.sampleRoster, want)
		}
	}
}

// Every refusal names the variable, and none ever prints a value.
func TestLoadConfigRefuses(t *testing.T) {
	cases := []struct {
		name string
		edit func(map[string]string)
		want string
	}{
		{"no data directory", func(m map[string]string) { delete(m, "DATA_DIR") }, "DATA_DIR is not set"},
		{"no parent passcode", func(m map[string]string) { delete(m, "PARENT_PASSCODE") }, "PARENT_PASSCODE is not set"},
		{"no coach passcode", func(m map[string]string) { delete(m, "COACH_PASSCODE") }, "COACH_PASSCODE is not set"},
		{"short passcode", func(m map[string]string) { m["COACH_PASSCODE"] = "x7q2" }, "COACH_PASSCODE is shorter"},
		{"the same passcode twice", func(m map[string]string) { m["COACH_PASSCODE"] = m["PARENT_PASSCODE"] }, "are the same"},
		{"half a Google client", func(m map[string]string) { m["GOOGLE_CLIENT_ID"] = "client.apps.example" }, "set all four"},
		{"a sample roster neither on nor off", func(m map[string]string) { m["SAMPLE_ROSTER"] = "maybe" }, "SAMPLE_ROSTER must be on or off"},
	}
	for _, tc := range cases {
		m := good()
		tc.edit(m)
		_, err := loadConfig(env(m))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", tc.name, err, tc.want)
			continue
		}
		for k, v := range m {
			if k != "DATA_DIR" && v != "" && strings.Contains(err.Error(), v) {
				t.Errorf("%s: the error prints %s's value", tc.name, k)
			}
		}
	}
}

func TestLoadConfigReadsTheAllowlist(t *testing.T) {
	m := good()
	m["GOOGLE_CLIENT_ID"] = "client.apps.example"
	m["GOOGLE_CLIENT_SECRET"] = "a-client-secret"
	m["OAUTH_REDIRECT_URL"] = "https://bleacher-buzz.example/api/auth/callback"
	m["SESSION_SECRET"] = "a-session-secret"
	m["ADMIN_EMAILS"] = "coach.one@example.com, coach.two@example.com"
	m["ADMIN_DOMAINS"] = "team.example.org"
	cfg, err := loadConfig(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.admins.Emails) != 2 || len(cfg.admins.Domains) != 1 {
		t.Errorf("allowlist: %+v", cfg.admins)
	}
}
