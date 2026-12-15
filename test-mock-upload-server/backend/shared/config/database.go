package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
)

type DatabaseConfig struct {
	URL      string
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
	SSLCA    string
}

func LoadDatabase() DatabaseConfig {
	sslMode := strings.TrimSpace(os.Getenv("DB_SSLMODE"))
	if sslMode == "" {
		sslMode = "require"
	}
	port := strings.TrimSpace(os.Getenv("DB_PORT"))
	if port == "" {
		port = "5432"
	}
	return DatabaseConfig{
		URL:      firstEnv("DATABASE_URL", "POSTGRESQL_URL"),
		Host:     strings.TrimSpace(os.Getenv("DB_HOST")),
		Port:     port,
		User:     strings.TrimSpace(os.Getenv("DB_USER")),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     strings.TrimSpace(os.Getenv("DB_NAME")),
		SSLMode:  sslMode,
		SSLCA:    strings.TrimSpace(firstEnv("DB_SSL_CA_PATH", "DB_SSL_CA")),
	}
}

func (c DatabaseConfig) Enabled() bool {
	return c.URL != "" || c.Host != "" || c.User != "" || c.Name != ""
}

func (c DatabaseConfig) DSN() (string, error) {
	if !c.Enabled() {
		return "", errors.New("set DATABASE_URL or DB_HOST, DB_USER, DB_PASSWORD, and DB_NAME")
	}
	if c.URL != "" {
		return withSSL(c.URL, c.SSLMode, c.SSLCA)
	}
	if c.Host == "" || c.User == "" || c.Password == "" || c.Name == "" {
		return "", errors.New("set DATABASE_URL or DB_HOST, DB_USER, DB_PASSWORD, and DB_NAME")
	}
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, c.Port),
		Path:   "/" + c.Name,
	}
	return withSSL(u.String(), c.SSLMode, c.SSLCA)
}

func withSSL(raw, sslMode, sslCA string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", errors.New("DATABASE_URL must be a postgres:// or postgresql:// URL")
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return "", errors.New("DATABASE_URL must be a postgres:// or postgresql:// URL")
	}
	query := u.Query()
	if query.Get("sslmode") == "" && sslMode != "" {
		query.Set("sslmode", sslMode)
	}
	if sslCA != "" && query.Get("sslrootcert") == "" {
		query.Set("sslrootcert", sslCA)
	}
	u.RawQuery = query.Encode()
	return u.String(), nil
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}
