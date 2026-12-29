package environment

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"

	"Murot-pa/core-api/cache"
	config_cache "Murot-pa/core-api/internal/cache/config"
)

type Deps struct {
	AppName string
	AppEnv  string
	AppPort string

	AccessCorsWebDashboard string
	AccessCorsBotWhatsApp  string

	MinIODomain             string
	MinIOPort               string
	MinIOUseSSL             bool
	MinIOAccessKey          string
	MinIOSecretKey          string
	MinIOSignedURLExpireSec int
	MinIOMediaBucket        string

	MeiliDomain string
	MeiliPort   string
	MeiliKey    string

	PostgresDBDomain string
	PostgresDBUser   string
	PostgresDBPort   string
	PostgresDBPass   string
	PostgresDBName   string
	PostgresSSLMode  string
	PostgresTimezone string

	BotWhatsAppAPIScheme string
	BotWhatsAppDomain    string
	BotWhatsAppAPIPort   string
	BotWhatsAppAPIURL    string
}

func Load() (*Deps, error) {
	// Baca file .env (kalau ada). Variabel yang sudah diset di shell/OS tidak ditimpa.
	_ = godotenv.Load()

	useSSL, err := parseBool("MINIO_USE_SSL", false)
	if err != nil {
		return nil, err
	}

	expireSec, err := parseInt("MINIO_SIGNED_URL_EXPIRE_SEC", 500)
	if err != nil {
		return nil, err
	}

	cache.ServerKeyHMACSHA256 = getOrDefault("PASSWORD_HASH_SECRET", "7b8c9d0e1f2a3b4c5d6e7f8091a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4")
	cache.ServerKeyAES256GCM = getOrDefault("SERVER_KEY_AES_256_GCM", "3031323334353637383961626364656630313233343536373839616263646566")

	deps := &Deps{
		AppName: getOrDefault("APPNAME", "Backend"),
		AppEnv:  getOrDefault("APPENV", "dev"),
		// main.go menulis ":" + AppPort, jadi buang ":" kalau di .env ditulis ":8080".
		AppPort: strings.TrimPrefix(getOrDefault("APPPORT", "8080"), ":"),

		AccessCorsWebDashboard: strings.TrimSpace(os.Getenv("ACCESS_CORS_WEB_DASHBOARD")),
		AccessCorsBotWhatsApp:  strings.TrimSpace(os.Getenv("ACCESS_CORS_BOT_WHATSAPP")),

		MinIODomain:             getOrDefault("MINIO_DOMAIN", "127.0.0.1"),
		MinIOPort:               getOrDefault("MINIO_PORT", "9000"),
		MinIOUseSSL:             useSSL,
		MinIOAccessKey:          strings.TrimSpace(os.Getenv("MINIO_ACCESS_KEY")),
		MinIOSecretKey:          strings.TrimSpace(os.Getenv("MINIO_SECRET_KEY")),
		MinIOSignedURLExpireSec: expireSec,
		MinIOMediaBucket:        strings.TrimSpace(os.Getenv("MINIO_MEDIA_BUCKET")),

		MeiliDomain: getOrDefault("MEILI_DOMAIN", "localhost"),
		MeiliPort:   getOrDefault("MEILI_PORT", "7700"),
		MeiliKey:    strings.TrimSpace(os.Getenv("MEILI_KEY")),

		PostgresDBDomain: getOrDefault("POSTGRES_DB_DOMAIN", "localhost"),
		PostgresDBUser:   getOrDefault("POSTGRES_DB_USER", "burung_admin"),
		PostgresDBPort:   getOrDefault("POSTGRES_DB_PORT", "5432"),
		PostgresDBPass:   strings.TrimSpace(os.Getenv("POSTGRES_DB_PASS")),
		PostgresDBName:   getOrDefault("POSTGRES_DB_NAME", "murot_pa_DB"),
		PostgresSSLMode:  getOrDefault("POSTGRES_SSL_MODE", "disable"),
		PostgresTimezone: getOrDefault("POSTGRES_TIMEZONE", "Asia/Jakarta"),

		BotWhatsAppAPIScheme: strings.ToLower(strings.TrimSpace(getOrDefault("BOT_WHATSAPP_API_SCHEME", "http"))),
		BotWhatsAppDomain:    strings.TrimSpace(getOrDefault("BOT_WHATSAPP_DOMAIN", "127.0.0.1")),
		BotWhatsAppAPIPort:   strings.TrimPrefix(strings.TrimSpace(getOrDefault("BOT_WHATSAPP_API_PORT", "8081")), ":"),
		BotWhatsAppAPIURL:    strings.TrimSpace(getOrDefault("BOT_WHATSAPP_API_URL", "/api/v1")),
	}

	if deps.BotWhatsAppAPIScheme != "http" && deps.BotWhatsAppAPIScheme != "https" {
		return nil, fmt.Errorf("BOT_WHATSAPP_API_SCHEME tidak valid: %q (harus http atau https)", deps.BotWhatsAppAPIScheme)
	}
	if deps.BotWhatsAppDomain == "" {
		return nil, fmt.Errorf("BOT_WHATSAPP_DOMAIN wajib diisi di .env")
	}

	botHost := deps.BotWhatsAppDomain
	if deps.BotWhatsAppAPIPort != "" {
		botHost = net.JoinHostPort(deps.BotWhatsAppDomain, deps.BotWhatsAppAPIPort)
	}

	botPath := ""
	if trimmed := strings.Trim(deps.BotWhatsAppAPIURL, "/"); trimmed != "" {
		botPath = "/" + trimmed
	}

	botURL := &url.URL{
		Scheme: deps.BotWhatsAppAPIScheme,
		Host:   botHost,
		Path:   botPath,
	}

	fmt.Println("ini Url Untuk Bot Whatsapp: ", botURL.String())
	config_cache.BotWhatsappAPIURL = botURL.String()

	// Nilai wajib: kalau kosong lebih baik gagal di awal dengan pesan jelas
	// daripada gagal samar-samar saat konek ke Postgres/MinIO/Meilisearch.
	var kosong []string
	for k, v := range map[string]string{
		"POSTGRES_DB_PASS": deps.PostgresDBPass,
		"MINIO_ACCESS_KEY": deps.MinIOAccessKey,
		"MINIO_SECRET_KEY": deps.MinIOSecretKey,
		"MEILI_KEY":        deps.MeiliKey,
	} {
		if v == "" {
			kosong = append(kosong, k)
		}
	}
	if len(kosong) > 0 {
		return nil, fmt.Errorf("env wajib belum diisi: %s", strings.Join(kosong, ", "))
	}

	return deps, nil
}

func getOrDefault(key, fallback string) string {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	return strings.TrimSpace(val)
}

func parseBool(key string, fallback bool) (bool, error) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(val))
	if err != nil {
		return false, fmt.Errorf("env %s tidak valid (bool): %w", key, err)
	}
	return parsed, nil
}

func parseInt(key string, fallback int) (int, error) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return 0, fmt.Errorf("env %s tidak valid (int): %w", key, err)
	}
	return parsed, nil
}
