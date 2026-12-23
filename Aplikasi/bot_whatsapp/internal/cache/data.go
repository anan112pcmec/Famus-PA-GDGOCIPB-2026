package cache

import (
	rate_limit_cache "Murot-pa/bot-whatsapp/internal/cache/rate_limit"
	users_cache "Murot-pa/bot-whatsapp/internal/cache/users"
)

var GlobalUsersDataCache users_cache.InternalUsersDataCache
var GlobalModelRateLimitCache rate_limit_cache.InternalModelRateLimitCache
