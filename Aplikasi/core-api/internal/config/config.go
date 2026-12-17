package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string

	MeiliURL    string
	MeiliAPIKey string

	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string
	MinioUseSSL    bool

	GeminiAPIKey string
	GeminiModel  string

	BotURL        string
	InternalToken string
}

func Load() Config {
	_ = godotenv.Load() // .env opsional

	return Config{
		Port:        get("PORT", "8080"),
		DatabaseURL: get("DATABASE_URL", "postgres://Murot:Murot@localhost:5432/Murot?sslmode=disable"),

		MeiliURL:    get("MEILI_URL", "http://localhost:7700"),
		MeiliAPIKey: get("MEILI_API_KEY", "Murot-dev-master-key"),

		MinioEndpoint:  get("MINIO_ENDPOINT", "localhost:9000"),
		MinioAccessKey: get("MINIO_ACCESS_KEY", "Murot"),
		MinioSecretKey: get("MINIO_SECRET_KEY", "Murot-dev-secret"),
		MinioBucket:    get("MINIO_BUCKET", "Murot-media"),
		MinioUseSSL:    get("MINIO_USE_SSL", "false") == "true",

		GeminiAPIKey: get("GEMINI_API_KEY", ""),
		GeminiModel:  get("GEMINI_MODEL", "gemini-2.5-flash"),

		BotURL:        get("BOT_URL", "http://localhost:8081"),
		InternalToken: get("INTERNAL_TOKEN", "change-me"),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
