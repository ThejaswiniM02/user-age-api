package config

import "os"

type Config struct {
	DBDSN string
	Port  string
}

func Load() *Config {
	return &Config{
		DBDSN: getEnv("DB_DSN", "postgres://postgres:postgres@localhost:5432/userdb?sslmode=disable"),
		Port:  getEnv("PORT", "3000"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}