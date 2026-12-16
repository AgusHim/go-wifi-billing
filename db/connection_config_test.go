package db

import (
	"net/url"
	"testing"
)

func TestPostgresURLFromEnvBuildsHostConnection(t *testing.T) {
	t.Setenv("POSTGRES_URL", "")
	t.Setenv("DB_HOST", "host.docker.internal")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "billing")
	t.Setenv("DB_PASSWORD", "p@ss:word")
	t.Setenv("DB_NAME", "wifi")
	dsn, err := PostgresURLFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	password, _ := u.User.Password()
	if u.Host != "host.docker.internal:5432" || u.Path != "/wifi" || password != "p@ss:word" {
		t.Fatalf("unexpected connection URL: host=%q path=%q password=%q", u.Host, u.Path, password)
	}
}

func TestPostgresURLFromEnvRequiresCompleteHostConfig(t *testing.T) {
	t.Setenv("POSTGRES_URL", "")
	t.Setenv("DB_HOST", "host.docker.internal")
	t.Setenv("DB_USER", "billing")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "wifi")
	t.Setenv("DB_PORT", "5432")
	if _, err := PostgresURLFromEnv(); err == nil {
		t.Fatal("expected an error for missing database password")
	}
}
