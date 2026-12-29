// Package config reads server settings from the environment.
package config

import (
	"os"
	"strconv"
	"strings"
)

// Database is the PostgreSQL connection. An empty Host means "use mock data".
type Database struct{ Host, Port, Name, User, Password, SSLMode string }

// ObjectStore is the MinIO connection for film files. An empty Endpoint means none.
type ObjectStore struct {
	Endpoint, Bucket, AccessKey, SecretKey string
	TLS                                    bool
}

type Config struct {
	Database    Database
	ObjectStore ObjectStore
	SampleData  bool // fill an empty database with the sample films

	Addr            string
	AllowedOrigins  []string
	StorageCapacity int64
	DataDir         string // holds users.json
	AdminUsername   string
	AdminPassword   string // used once, when there are no accounts yet
	SecureCookies   bool   // set when the site is served over HTTPS
	TrustProxy      bool   // take client addresses from X-Forwarded-For
	ConvertDir      string // holds the pieces of films being converted
	ConvertLimit    int    // conversions at once; 0 turns converting off
}

// Load returns the configuration, with defaults suited to local development.
func Load() Config {
	return Config{
		Database: Database{Host: env("CINEMATHEQUE_DB_HOST", ""), Port: env("CINEMATHEQUE_DB_PORT", "5432"), Name: env("CINEMATHEQUE_DB_NAME", "cinematic"),
			User: env("CINEMATHEQUE_DB_USER", ""), Password: os.Getenv("CINEMATHEQUE_DB_PASSWORD"), SSLMode: env("CINEMATHEQUE_DB_SSLMODE", "prefer")},
		ObjectStore: ObjectStore{Endpoint: env("CINEMATHEQUE_S3_ENDPOINT", ""), Bucket: env("CINEMATHEQUE_S3_BUCKET", "cinematic"),
			AccessKey: env("CINEMATHEQUE_S3_ACCESS_KEY", ""), SecretKey: os.Getenv("CINEMATHEQUE_S3_SECRET_KEY"), TLS: env("CINEMATHEQUE_S3_TLS", "false") == "true"},
		SampleData:      env("CINEMATHEQUE_SAMPLE_DATA", "false") == "true",
		Addr:            env("CINEMATHEQUE_ADDR", "127.0.0.1:8080"),
		AllowedOrigins:  split(env("CINEMATHEQUE_ALLOWED_ORIGINS", "http://localhost:5180,http://127.0.0.1:5180,http://localhost:4180,http://127.0.0.1:4180")),
		StorageCapacity: 2_000_000_000_000,
		DataDir:         env("CINEMATHEQUE_DATA_DIR", "data"),
		AdminUsername:   env("CINEMATHEQUE_ADMIN_USERNAME", "herbst"),
		AdminPassword:   os.Getenv("CINEMATHEQUE_ADMIN_PASSWORD"),
		SecureCookies:   env("CINEMATHEQUE_SECURE_COOKIES", "false") == "true",
		TrustProxy:      env("CINEMATHEQUE_TRUST_PROXY", "false") == "true",
		ConvertDir:      env("CINEMATHEQUE_CONVERT_DIR", os.TempDir()),
		ConvertLimit:    number("CINEMATHEQUE_CONVERT_LIMIT", 2),
	}
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func number(key string, fallback int) int {
	if n, err := strconv.Atoi(env(key, "")); err == nil {
		return n
	}
	return fallback
}

func split(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
