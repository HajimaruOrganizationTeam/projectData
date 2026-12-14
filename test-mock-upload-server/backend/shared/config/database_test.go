package config

import (
	"strings"
	"testing"
)

func TestDatabaseDSNFromServiceURL(t *testing.T) {
	cfg := DatabaseConfig{
		URL:     "postgres://avnadmin:secret@db.example:24799/defaultdb",
		SSLMode: "require",
		SSLCA:   "certs/ca.pem",
	}
	dsn, err := cfg.DSN()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(dsn, "sslmode=require") || !strings.Contains(dsn, "sslrootcert=certs%2Fca.pem") {
		t.Fatalf("DSN() = %q", dsn)
	}
}

func TestDatabaseDSNFromFields(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "db.example",
		Port:     "24799",
		User:     "avnadmin",
		Password: "p@ss:word",
		Name:     "defaultdb",
		SSLMode:  "require",
	}
	dsn, err := cfg.DSN()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dsn, "postgres://avnadmin:") || !strings.Contains(dsn, "@db.example:24799/defaultdb") {
		t.Fatalf("DSN() = %q", dsn)
	}
	if !strings.Contains(dsn, "sslmode=require") {
		t.Fatalf("DSN() = %q", dsn)
	}
}

func TestDatabaseDSNRequiresValues(t *testing.T) {
	if _, err := (DatabaseConfig{}).DSN(); err == nil {
		t.Fatal("expected missing database settings to fail")
	}
}
