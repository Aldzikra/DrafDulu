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
		LLMAPIKey:     firstNonEmpty(os.Getenv("LLM_API_KEY"), os.Getenv("GEMINI_API_KEY")),
		LLMBaseURL:    getenv("LLM_BASE_URL", "https://generativelanguage.googleapis.com/v1beta/openai"),
		LLMModel:      getenv("LLM_MODEL", "gemini-3.5-flash-lite"),
		AllowedOrigin: getenv("ALLOWED_ORIGIN", "http://localhost:3000"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
