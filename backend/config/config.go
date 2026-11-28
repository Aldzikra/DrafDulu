package config

import (
	"os"
	"strings"
)

// Config menampung seluruh konfigurasi aplikasi yang dibaca dari environment.
type Config struct {
	Port          string
	DatabaseURL   string
	LLMAPIKey     string
	LLMBaseURL    string
	LLMModel      string
	AllowedOrigin string
	JWTSecret     string
}

// Load membaca environment dan mengembalikan Config dengan nilai default
// yang aman untuk pengembangan lokal.
func Load() Config {
	loadDotEnv(".env")
	return Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		LLMAPIKey:     firstNonEmpty(os.Getenv("LLM_API_KEY"), os.Getenv("GEMINI_API_KEY")),
		LLMBaseURL:    getenv("LLM_BASE_URL", "https://generativelanguage.googleapis.com/v1beta/openai"),
		LLMModel:      getenv("LLM_MODEL", "gemini-3.5-flash-lite"),
		AllowedOrigin: getenv("ALLOWED_ORIGIN", "http://localhost:3000"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
	}
}

// loadDotEnv mengisi env dari file KEY=VALUE (untuk lokal). Env yang sudah ada tidak ditimpa;
// file tidak ada = diabaikan (produksi memakai env asli).
func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		k = strings.TrimSpace(strings.TrimPrefix(k, "export "))
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, v)
		}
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
