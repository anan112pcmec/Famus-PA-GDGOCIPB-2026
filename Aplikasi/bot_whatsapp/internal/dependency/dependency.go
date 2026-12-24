package dependency

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"

	config_cache "Murot-pa/bot-whatsapp/internal/cache/config"
)

type Deps struct {
	CoreApiUrl string

	HttpRouterName string
	HttpRouterPort string

	WebsocketName string
	WebsocketPort string
}

func Load(ctx context.Context) (*Deps, error) {
	_ = godotenv.Load()

	deps := &Deps{
		CoreApiUrl:     getOrDefault("CORE_API_URL", "None"),
		HttpRouterName: getOrDefault("HTTP_ROUTER_NAME", "None"),
		HttpRouterPort: getOrDefault("HTTP_ROUTER_PORT", "None"),
		WebsocketName:  getOrDefault("WEBSOCKET_NAME", "None"),
		WebsocketPort:  getOrDefault("WEBSOCKET_PORT", "None"),
	}

	config_cache.PostgresDBUrl = getOrDefault("DATABASE_URL", "None")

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
