// Package testdb gives integration tests a real, empty PostgreSQL database
// with every migration applied.
package testdb

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

const urlVariable = "WMS_TEST_DATABASE_URL"

// New creates a database on the server at WMS_TEST_DATABASE_URL and drops it
// when the test ends. The database named in that URL is never changed. The test
// is skipped when the variable is not set.
func New(t *testing.T) *sql.DB {
	t.Helper()
	serverURL := os.Getenv(urlVariable)
	if serverURL == "" {
		t.Skipf("set %s to run integration tests", urlVariable)
	}
	target, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("%s is not a valid URL", urlVariable)
	}

	server := open(t, target)
	name := "wms_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	run(t, server, "CREATE DATABASE "+name)
	t.Cleanup(func() {
		run(t, server, "DROP DATABASE "+name+" WITH (FORCE)")
		server.Close()
	})

	target.Path = "/" + name
	query := target.Query()
	query.Set("TimeZone", "Asia/Jakarta")
	target.RawQuery = query.Encode()
	db := open(t, target)
	t.Cleanup(func() { db.Close() })
	migrate(t, db)
	return db
}

func migrate(t *testing.T, db *sql.DB) {
	t.Helper()
	_, source, _, _ := runtime.Caller(0)
	files, err := filepath.Glob(filepath.Join(filepath.Dir(source), "..", "..", "migrations", "*.up.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found: %v", err)
	}
	for _, file := range files { // Glob sorts by name, which is the version order.
		statements, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(statements)); err != nil {
			t.Fatalf("%s: %v", filepath.Base(file), err)
		}
	}
}

func open(t *testing.T, target *url.URL) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", target.String())
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func run(t *testing.T, db *sql.DB, statement string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, statement); err != nil {
		t.Errorf("%s: %v", statement, err)
	}
}
