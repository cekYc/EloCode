// Package config reads the server's settings from the environment.
package config

import (
	"crypto/rand"
	"log"
	"os"
	"strconv"
)

type Config struct {
	Port           string
	DatabaseURL    string // empty: keep everything in memory
	RedisURL       string // empty: single-process matchmaking
	AnonymizerURL  string
	JWTSecret      []byte
	AllowedOrigins string // comma-separated list of web origins
	TrustedProxies string // comma-separated addresses of reverse proxies
	SandboxEnabled bool
}

func Load() Config {
	sandbox, _ := strconv.ParseBool(os.Getenv("SANDBOX_ENABLED"))
	return Config{
		Port:           env("PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		RedisURL:       os.Getenv("REDIS_URL"),
		AnonymizerURL:  env("ANONYMIZER_URL", "http://localhost:8090"),
		JWTSecret:      jwtSecret(),
		AllowedOrigins: env("ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173"),
		TrustedProxies: os.Getenv("TRUSTED_PROXIES"),
		SandboxEnabled: sandbox,
	}
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

// jwtSecret never falls back to a value that is in the repository: anyone could
// sign themselves in as any user with it.
func jwtSecret() []byte {
	if v := os.Getenv("JWT_SECRET"); v != "" {
		return []byte(v)
	}
	log.Println("[Config] JWT_SECRET is not set: using a random one, so sign-ins end when the server restarts")
	secret := make([]byte, 32)
	rand.Read(secret) // never fails since Go 1.24
	return secret
}
