package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
	_ "time/tzdata" // The runtime image has no time zone database.
)

const (
	EnvDevelopment = "development"
	EnvTest        = "test"

	minProductionSecretLength = 32
	placeholderSecretPrefix   = "change-me"
)

// Validate rejects settings the server must not start with.
func (c Config) Validate() error {
	if c.JWT.Secret == "" {
		return errors.New("JWT_SECRET is required")
	}
	if !c.App.AllowsDemoData() {
		if len(c.JWT.Secret) < minProductionSecretLength {
			return fmt.Errorf("JWT_SECRET must have at least %d characters when APP_ENV=%s", minProductionSecretLength, c.App.Env)
		}
		if strings.HasPrefix(c.JWT.Secret, placeholderSecretPrefix) {
			return errors.New("JWT_SECRET still has the placeholder value from .env.example")
		}
	}
	if _, err := c.Database.Location(); err != nil {
		return fmt.Errorf("DB_TZ: %w", err)
	}
	return nil
}

// AllowsDemoData reports whether well-known demo accounts and weak secrets are
// acceptable. Any environment that is not explicitly known counts as production.
func (a App) AllowsDemoData() bool {
	return a.Env == EnvDevelopment || a.Env == EnvTest
}

// Location is the time zone in which the database cuts days.
func (d Database) Location() (*time.Location, error) {
	return time.LoadLocation(d.Tz)
}

func (d Database) URL() string {
	target := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(d.User, d.Password),
		Host:     net.JoinHostPort(d.Host, d.Port),
		Path:     "/" + d.Name,
		RawQuery: url.Values{"sslmode": {d.SSLMode}, "TimeZone": {d.Tz}}.Encode(),
	}
	return target.String()
}
