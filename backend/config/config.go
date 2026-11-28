package config

import "os"

// Config menampung seluruh konfigurasi aplikasi yang dibaca dari environment.
type Config struct {
	Port          string
	DatabaseURL   string
	LLMAPIKey     string
	LLMBaseURL    string
	LLMModel      string
	AllowedOrigin string
}

// Load membaca environment dan mengembalikan Config dengan nilai default
// yang aman untuk pengembangan lokal.
func Load() Config {
	return Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		LLMAPIKey:     os.Getenv("LLM_API_KEY"),
		LLMBaseURL:    getenv("LLM_BASE_URL", "https://api.openai.com/v1"),
		LLMModel:      getenv("LLM_MODEL", "gpt-4o-mini"),
		AllowedOrigin: getenv("ALLOWED_ORIGIN", "http://localhost:3000"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
