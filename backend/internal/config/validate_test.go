package config

import (
	"strings"
	"testing"

	"github.com/lib/pq"
)

func TestValidateRejectsUnsafeSettings(t *testing.T) {
	strong := strings.Repeat("s", minProductionSecretLength)
	for name, test := range map[string]struct {
		env, secret, zone string
		valid             bool
	}{
		"development with a short secret": {"development", "short", "Asia/Jakarta", true},
		"missing secret":                  {"development", "", "Asia/Jakarta", false},
		"production with strong secret":   {"production", strong, "Asia/Jakarta", true},
		"production with a short secret":  {"production", "short", "Asia/Jakarta", false},
		"production with the placeholder": {"production", "change-me-minimum-32-characters-long", "Asia/Jakarta", false},
		"misspelled environment":          {"developement", "short", "Asia/Jakarta", false},
		"unknown time zone":               {"development", "short", "Asia/Nowhere", false},
	} {
		conf := Config{App: App{Env: test.env}, JWT: JWT{Secret: test.secret}, Database: Database{Tz: test.zone}}
		if err := conf.Validate(); (err == nil) != test.valid {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestDatabaseURLKeepsSpecialCharacters(t *testing.T) {
	conf := Database{Host: "db", Port: "5432", User: "app user", Password: `p@ss/w:rd 'x'`, Name: "wms-gudangin", Tz: "Asia/Jakarta", SSLMode: "disable"}
	dsn, err := pq.ParseURL(conf.URL())
	if err != nil {
		t.Fatalf("invalid URL: %v", err)
	}
	for _, part := range []string{`password='p@ss/w:rd \'x\''`, "user='app user'", "TimeZone='Asia/Jakarta'"} {
		if !strings.Contains(dsn, part) {
			t.Errorf("connection string misses %s in %s", part, dsn)
		}
	}
}
