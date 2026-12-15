package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/joho/godotenv"
)

var accountIDPattern = regexp.MustCompile(`^[a-fA-F0-9]{32}$`)

type Config struct {
	AccountID  string
	AccessKey  string
	SecretKey  string
	Bucket     string
	PublicBase string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	cfg := Config{
		AccountID:  os.Getenv("R2_ACCOUNT_ID"),
		AccessKey:  os.Getenv("R2_ACCESS_KEY_ID"),
		SecretKey:  os.Getenv("R2_SECRET_ACCESS_KEY"),
		Bucket:     os.Getenv("R2_BUCKET"),
		PublicBase: strings.TrimRight(os.Getenv("R2_PUBLIC_BASE_URL"), "/"),
	}
	if !accountIDPattern.MatchString(cfg.AccountID) || cfg.AccessKey == "" || cfg.SecretKey == "" || cfg.Bucket == "" {
		return Config{}, errors.New("set R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY, and R2_BUCKET")
	}
	if cfg.PublicBase != "" {
		u, err := url.Parse(cfg.PublicBase)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
			return Config{}, errors.New("R2_PUBLIC_BASE_URL must be an HTTPS URL without a query or fragment")
		}
	}
	return cfg, nil
}

func ListenAddress() string {
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	if addr := os.Getenv("LISTEN_ADDR"); addr != "" {
		return addr
	}
	return "127.0.0.1:8081"
}
