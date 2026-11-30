package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv             string
	Port               string
	DatabaseURL        string
	DatabaseURLDirect  string
	SupabaseURL        string
	SupabaseJWKSURL    string
	SupabaseJWTIssuer  string
	CORSAllowedOrigins []string
	YouTubeAPIKey      string // opsional; hanya dibutuhkan provider YouTube
	WikipediaContact   string // opsional; kontak User-Agent provider Wikipedia
}

func Load() (*Config, error) {
	// Abaikan error: di production env diset langsung, tanpa file .env.
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:             getEnv("APP_ENV", "development"),
		Port:               getEnv("PORT", "8080"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		DatabaseURLDirect:  os.Getenv("DATABASE_URL_DIRECT"),
		SupabaseURL:        os.Getenv("SUPABASE_URL"),
		SupabaseJWKSURL:    os.Getenv("SUPABASE_JWKS_URL"),
		SupabaseJWTIssuer:  os.Getenv("SUPABASE_JWT_ISSUER"),
		CORSAllowedOrigins: splitCSV(os.Getenv("CORS_ALLOWED_ORIGINS")),
		YouTubeAPIKey:      os.Getenv("YOUTUBE_API_KEY"),
		WikipediaContact:   os.Getenv("WIKIPEDIA_CONTACT"),
	}

	// Untuk saat ini hanya DATABASE_URL yang wajib.
	// Variabel Supabase JWT akan diwajibkan di langkah 5.
	if cfg.DatabaseURL == "" {
	return nil, fmt.Errorf("DATABASE_URL wajib diisi")
	}
	if cfg.SupabaseJWKSURL == "" {
		return nil, fmt.Errorf("SUPABASE_JWKS_URL wajib diisi")
	}
	if cfg.SupabaseJWTIssuer == "" {
		return nil, fmt.Errorf("SUPABASE_JWT_ISSUER wajib diisi")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}