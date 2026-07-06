package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	NtfyBaseURL string
	NtfyTopic   string
}

func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://notify:notify@localhost:5433/notifydb?sslmode=disable"),
		NtfyBaseURL: getEnv("NTFY_BASE_URL", "https://ntfy.sh"),
		NtfyTopic:   getEnv("NTFY_TOPIC", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
