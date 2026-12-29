package dependency

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"

	"Murot-pa/bot-whatsapp/internal/bot"
	"Murot-pa/bot-whatsapp/internal/cache"
	config_cache "Murot-pa/bot-whatsapp/internal/cache/config"
	rate_limit_cache "Murot-pa/bot-whatsapp/internal/cache/rate_limit"
	users_cache "Murot-pa/bot-whatsapp/internal/cache/users"
	models_enums "Murot-pa/bot-whatsapp/internal/enums/models"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

type Deps struct {
	AppName      string
	PgDbDomain   string
	PgDbPort     string
	PgDbUser     string
	PgDbPass     string
	PgDbName     string
	PgDbSslMode  string
	PgDbTimezone string

	CoreApiScheme string
	CoreApiDomain string
	CoreApiPort   string
	CoreApiUrl    string

	HttpRouterPort string
	WebsocketPort  string

	MessageClassificationSkillPath string
	PersonaSkillPath               string
	ContactClassificationSkillPath string
}

func LoadWithEnv(ctx context.Context) (*Deps, error) {
	log.Println("[LoadWithEnv] starting environment loading")

	if err := godotenv.Load(); err != nil {
		log.Printf("[LoadWithEnv] godotenv.Load() returned error (continuing): %v", err)
	} else {
		log.Println("[LoadWithEnv] .env file loaded successfully")
	}

	deps := &Deps{
		AppName:      getOrDefault("NAME", "None"),
		PgDbDomain:   getOrDefault("POSTGRES_DB_DOMAIN", "None"),
		PgDbPort:     getOrDefault("POSTGRES_DB_PORT", "None"),
		PgDbUser:     getOrDefault("POSTGRES_DB_USER", "None"),
		PgDbPass:     getOrDefault("POSTGRES_DB_PASS", "None"),
		PgDbName:     getOrDefault("POSTGRES_DB_NAME", "None"),
		PgDbSslMode:  getOrDefault("POSTGRES_SSL_MODE", "None"),
		PgDbTimezone: getOrDefault("POSTGRES_TIMEZONE", "None"),

		CoreApiScheme: getOrDefault("CORE_API_SCHEME", "None"),
		CoreApiDomain: getOrDefault("CORE_API_DOMAIN", "None"),
		CoreApiPort:   getOrDefault("CORE_API_PORT", "None"),
		CoreApiUrl:    getOrDefault("CORE_API_URL", "None"),

		HttpRouterPort: getOrDefault("HTTP_ROUTER_PORT", "None"),
		WebsocketPort:  getOrDefault("WEBSOCKET_PORT", "None"),

		MessageClassificationSkillPath: getOrDefault("MESSAGE_CLASSIFICATION_SKILL_PATH", "None"),
		PersonaSkillPath:               getOrDefault("PERSONA_SKILL_PATH", "None"),
		ContactClassificationSkillPath: getOrDefault("CONTACT_CLASSIFICATION_SKILL_PATH", "None"),
	}

	log.Printf(
		"[LoadWithEnv] loaded env config: AppName=%q PgDbDomain=%q PgDbPort=%q PgDbUser=%q PgDbPassSet=%v PgDbName=%q PgDbSslMode=%q PgDbTimezone=%q CoreApiScheme=%q CoreApiDomain=%q CoreApiPort=%q CoreApiUrl=%q HttpRouterPort=%q WebsocketPort=%q",
		deps.AppName,
		deps.PgDbDomain,
		deps.PgDbPort,
		deps.PgDbUser,
		deps.PgDbPass != "None" && deps.PgDbPass != "",
		deps.PgDbName,
		deps.PgDbSslMode,
		deps.PgDbTimezone,
		deps.CoreApiScheme,
		deps.CoreApiDomain,
		deps.CoreApiPort,
		deps.CoreApiUrl,
		deps.HttpRouterPort,
		deps.WebsocketPort,
	)
	log.Printf(
		"[LoadWithEnv] skill paths: MessageClassificationSkillPath=%q PersonaSkillPath=%q ContactClassificationSkillPath=%q",
		deps.MessageClassificationSkillPath,
		deps.PersonaSkillPath,
		deps.ContactClassificationSkillPath,
	)

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(deps.PgDbUser, deps.PgDbPass),
		Host:   fmt.Sprintf("%s:%s", deps.PgDbDomain, deps.PgDbPort),
		Path:   deps.PgDbName,
	}

	query := url.Values{}
	query.Set("sslmode", deps.PgDbSslMode)
	if tz := strings.TrimSpace(deps.PgDbTimezone); tz != "" && tz != "None" {
		query.Set("timezone", tz)
		log.Printf("[LoadWithEnv] postgres timezone query set to %q", tz)
	} else {
		log.Printf("[LoadWithEnv] postgres timezone query skipped (raw=%q)", deps.PgDbTimezone)
	}
	u.RawQuery = query.Encode()

	config_cache.PostgresDBUrl = u.String()
	log.Printf("[LoadWithEnv] config_cache.PostgresDBUrl set: %s", u.Redacted())

	scheme := strings.ToLower(strings.TrimSpace(deps.CoreApiScheme))
	domain := strings.TrimSpace(deps.CoreApiDomain)
	port := strings.TrimPrefix(strings.TrimSpace(deps.CoreApiPort), ":")
	path := strings.TrimSpace(deps.CoreApiUrl)

	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("CORE_API_SCHEME tidak valid: %q (harus http atau https)", deps.CoreApiScheme)
	}
	if domain == "" || domain == "None" {
		return nil, fmt.Errorf("CORE_API_DOMAIN wajib diisi di .env")
	}

	host := domain
	if port != "" && port != "None" {
		host = net.JoinHostPort(domain, port)
	}

	corePath := ""
	if path != "" && path != "None" {
		if trimmed := strings.Trim(path, "/"); trimmed != "" {
			corePath = "/" + trimmed
		}
	}

	coreURL := &url.URL{
		Scheme: scheme,
		Host:   host,
		Path:   corePath,
	}
	config_cache.CoreAPIURL = coreURL.String()
	log.Printf("[LoadWithEnv] config_cache.CoreAPIURL set: %s", config_cache.CoreAPIURL)

	var err error
	log.Printf("[LoadWithEnv] loading PromptMessageClassification from %q", deps.MessageClassificationSkillPath)
	if bot.PromptMessageClassification, err = loadPromptFile(deps.MessageClassificationSkillPath); err != nil {
		fmt.Println("Nih MessageClassification skill: ", func() string {
			s, _ := loadPromptFile(deps.MessageClassificationSkillPath)
			return s
		}())
		log.Printf("[LoadWithEnv] failed to load PromptMessageClassification from %q: %v", deps.MessageClassificationSkillPath, err)
		return nil, err
	}
	log.Printf("[LoadWithEnv] loaded PromptMessageClassification (len=%d)", len(bot.PromptMessageClassification))

	log.Printf("[LoadWithEnv] loading PromptPersona from %q", deps.PersonaSkillPath)
	if bot.PromptPersona, err = loadPromptFile(deps.PersonaSkillPath); err != nil {
		fmt.Println("Nih Persona skill: ", func() string {
			s, _ := loadPromptFile(deps.PersonaSkillPath)
			return s
		}())
		log.Printf("[LoadWithEnv] failed to load PromptPersona from %q: %v", deps.PersonaSkillPath, err)
		return nil, err
	}
	log.Printf("[LoadWithEnv] loaded PromptPersona (len=%d)", len(bot.PromptPersona))

	log.Printf("[LoadWithEnv] loading PromptContactClassification from %q", deps.ContactClassificationSkillPath)
	if bot.PromptContactClassification, err = loadPromptFile(deps.ContactClassificationSkillPath); err != nil {
		fmt.Println("Nih Persona PromptContactClassification: ", func() string {
			s, _ := loadPromptFile(deps.ContactClassificationSkillPath)
			return s
		}())
		log.Printf("[LoadWithEnv] failed to load PromptContactClassification from %q: %v", deps.ContactClassificationSkillPath, err)
		return nil, err
	}
	log.Printf("[LoadWithEnv] loaded PromptContactClassification (len=%d)", len(bot.PromptContactClassification))

	cache.GlobalUsersDataCache = users_cache.NewInternalUsersDataCache()
	go cache.GlobalUsersDataCache.WatchDeleteUserData(ctx)
	cache.GlobalModelRateLimitCache = rate_limit_cache.NewInternalModelRateLimitCache()
	go cache.GlobalModelRateLimitCache.WatchDeleteModelRateLimit(ctx)

	for model, _ := range models_enums.ModelEnumsCache {
		var modelGet pg_models.ModelRateLimit = pg_models.ModelRateLimit{
			Model: &model,
		}

		if resmodel, statusres := modelGet.Get(ctx); statusres != http.StatusOK {
			fmt.Println("Gagal mendapatkan data model: ", model)
		} else {
			for _, m := range resmodel {
				fmt.Println("Berhasil mendapatkan data model: ", model, "Dan memasukan nya ke dallam cache rate limit")
				cache.GlobalModelRateLimitCache.Add(&m)
			}
		}
	}

	log.Println("[LoadWithEnv] completed successfully")
	return deps, nil
}

func loadPromptFile(path string) (string, error) {
	p := strings.TrimSpace(path)
	if p == "" || p == "None" {
		return "", nil
	}

	data, err := os.ReadFile(p)
	if err != nil {
		return "", fmt.Errorf("gagal membaca file prompt (%s): %w", p, err)
	}

	return strings.TrimSpace(string(data)), nil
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
