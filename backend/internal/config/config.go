// Package config loads runtime configuration from environment variables.
// Everything here is plain, boring config loading -- no security logic lives here.
package config

import (
	"os"
	"strings"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	CORSOrigins    []string
	SeedAdminEmail string
	SeedAdminPass  string
	SeedUser1Email string
	SeedUser1Pass  string
	SeedUser2Email string
	SeedUser2Pass  string
	SeedUser3Email string
	SeedUser3Pass  string
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Load() Config {
	origins := getenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:3001")
	return Config{
		Port:           getenv("PORT", "8080"),
		DatabaseURL:    getenv("DATABASE_URL", "postgres://xss_app:xss_app_password@localhost:5432/xss_demo?sslmode=disable"),
		JWTSecret:      getenv("JWT_SECRET", "dev-only-secret-do-not-use-in-prod"),
		CORSOrigins:    strings.Split(origins, ","),
		SeedAdminEmail: getenv("SEED_ADMIN_EMAIL", "admin@hotelreviews.test"),
		SeedAdminPass:  getenv("SEED_ADMIN_PASSWORD", "AdminPass123!"),
		SeedUser1Email: getenv("SEED_USER1_EMAIL", "alice@hotelreviews.test"),
		SeedUser1Pass:  getenv("SEED_USER1_PASSWORD", "UserPass123!"),
		SeedUser2Email: getenv("SEED_USER2_EMAIL", "bob@hotelreviews.test"),
		SeedUser2Pass:  getenv("SEED_USER2_PASSWORD", "UserPass123!"),
		SeedUser3Email: getenv("SEED_USER3_EMAIL", "carol@hotelreviews.test"),
		SeedUser3Pass:  getenv("SEED_USER3_PASSWORD", "UserPass123!"),
	}
}
