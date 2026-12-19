package main

import (
	"log"
	"os"
	"strconv"
)

// Config reúne as opções do processo, todas vindas de variáveis de ambiente.
type Config struct {
	DatabaseURL  string
	BindAddr     string
	Port         string
	WebDir       string
	CookieSecure bool
}

func loadConfig() Config {
	cfg := Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		BindAddr:     envOr("BIND_ADDR", "127.0.0.1"),
		Port:         envOr("PORT", "8787"),
		WebDir:       envOr("WEB_DIR", "./web"),
		CookieSecure: envBool("COOKIE_SECURE", false),
	}
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL não definida (ex.: postgres://user:senha@localhost:5432/antibre?sslmode=disable)")
	}
	return cfg
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
