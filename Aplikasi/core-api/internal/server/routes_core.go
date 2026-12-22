package server

import "github.com/gofiber/fiber/v2"

// registerCoreRoutes mendaftarkan 64 endpoint core-api (16 target data x 4 CRUD) di bawah /api/v1.

// forward meneruskan method + prefix (dan sub-path apa pun di bawahnya, termasuk wildcard)
// ke satu handler. Contoh: "/users" -> juga menangkap "/users/", "/users/abc", "/users/a/b".
func forward(r fiber.Router, method, prefix string, h fiber.Handler) {
	r.Add(method, prefix, h)
	r.Add(method, prefix+"/*", h)
}

// registerCoreRoutes mendaftarkan 64 endpoint core-api (16 target data x 4 method) di bawah /api/v1.
// Isi tiap handler ada di handlers_postgres.go, handlers_index.go, handlers_media.go.
func (s *Server) registerCoreRoutes(v1 fiber.Router) {
	// ---- users ----
	forward(v1, fiber.MethodPost, "/users", s.createUser)
	forward(v1, fiber.MethodGet, "/users", s.getUser)
	forward(v1, fiber.MethodPatch, "/users", s.updateUser)
	forward(v1, fiber.MethodDelete, "/users", s.deleteUser)

	// ---- auth-sessions ----
	forward(v1, fiber.MethodPost, "/auth-sessions", s.createAuthSession)
	forward(v1, fiber.MethodGet, "/auth-sessions", s.getAuthSession)
	forward(v1, fiber.MethodPatch, "/auth-sessions", s.updateAuthSession)
	forward(v1, fiber.MethodDelete, "/auth-sessions", s.deleteAuthSession)

	// ---- user-ai-credentials ----
	forward(v1, fiber.MethodPost, "/user-ai-credentials", s.createUserAICredential)
	forward(v1, fiber.MethodGet, "/user-ai-credentials", s.getUserAICredential)
	forward(v1, fiber.MethodPatch, "/user-ai-credentials", s.updateUserAICredential)
	forward(v1, fiber.MethodDelete, "/user-ai-credentials", s.deleteUserAICredential)

	// ---- bot-sessions ----
	forward(v1, fiber.MethodPost, "/bot-sessions", s.createBotSession)
	forward(v1, fiber.MethodGet, "/bot-sessions", s.getBotSession)
	forward(v1, fiber.MethodPatch, "/bot-sessions", s.updateBotSession)
	forward(v1, fiber.MethodDelete, "/bot-sessions", s.deleteBotSession)

	// ---- consent-logs ----
	forward(v1, fiber.MethodPost, "/consent-logs", s.createConsentLog)
	forward(v1, fiber.MethodGet, "/consent-logs", s.getConsentLog)
	forward(v1, fiber.MethodPatch, "/consent-logs", s.updateConsentLog)
	forward(v1, fiber.MethodDelete, "/consent-logs", s.deleteConsentLog)

	// ---- user-custom-ai-prompts ----
	forward(v1, fiber.MethodPost, "/user-custom-ai-prompts", s.createUserCustomAIPrompt)
	forward(v1, fiber.MethodGet, "/user-custom-ai-prompts", s.getUserCustomAIPrompt)
	forward(v1, fiber.MethodPatch, "/user-custom-ai-prompts", s.updateUserCustomAIPrompt)
	forward(v1, fiber.MethodDelete, "/user-custom-ai-prompts", s.deleteUserCustomAIPrompt)

	// ---- user-settings ----
	forward(v1, fiber.MethodPost, "/user-settings", s.createUserSetting)
	forward(v1, fiber.MethodGet, "/user-settings", s.getUserSetting)
	forward(v1, fiber.MethodPatch, "/user-settings", s.updateUserSetting)
	forward(v1, fiber.MethodDelete, "/user-settings", s.deleteUserSetting)

	// ---- user-preferred-chat-types ----
	forward(v1, fiber.MethodPost, "/user-preferred-chat-types", s.createUserPreferredChatType)
	forward(v1, fiber.MethodGet, "/user-preferred-chat-types", s.getUserPreferredChatType)
	forward(v1, fiber.MethodPatch, "/user-preferred-chat-types", s.updateUserPreferredChatType)
	forward(v1, fiber.MethodDelete, "/user-preferred-chat-types", s.deleteUserPreferredChatType)

	// ---- user-preferred-relation-types ----
	forward(v1, fiber.MethodPost, "/user-preferred-relation-types", s.createUserPreferredRelationType)
	forward(v1, fiber.MethodGet, "/user-preferred-relation-types", s.getUserPreferredRelationType)
	forward(v1, fiber.MethodPatch, "/user-preferred-relation-types", s.updateUserPreferredRelationType)
	forward(v1, fiber.MethodDelete, "/user-preferred-relation-types", s.deleteUserPreferredRelationType)

	// ---- privacy-relation-exclusions ----
	forward(v1, fiber.MethodPost, "/privacy-relation-exclusions", s.createPrivacyRelationExclusion)
	forward(v1, fiber.MethodGet, "/privacy-relation-exclusions", s.getPrivacyRelationExclusion)
	forward(v1, fiber.MethodPatch, "/privacy-relation-exclusions", s.updatePrivacyRelationExclusion)
	forward(v1, fiber.MethodDelete, "/privacy-relation-exclusions", s.deletePrivacyRelationExclusion)

	// ---- chat-entities ----
	forward(v1, fiber.MethodPost, "/chat-entities", s.createChatEntity)
	forward(v1, fiber.MethodGet, "/chat-entities", s.getChatEntity)
	forward(v1, fiber.MethodPatch, "/chat-entities", s.updateChatEntity)
	forward(v1, fiber.MethodDelete, "/chat-entities", s.deleteChatEntity)

	// ---- scheduled-chats ----
	forward(v1, fiber.MethodPost, "/scheduled-chats", s.createScheduledChat)
	forward(v1, fiber.MethodGet, "/scheduled-chats", s.getScheduledChat)
	forward(v1, fiber.MethodPatch, "/scheduled-chats", s.updateScheduledChat)
	forward(v1, fiber.MethodDelete, "/scheduled-chats", s.deleteScheduledChat)

	// ---- transactions ----
	forward(v1, fiber.MethodPost, "/transactions", s.createTransaction)
	forward(v1, fiber.MethodGet, "/transactions", s.getTransaction)
	forward(v1, fiber.MethodPatch, "/transactions", s.updateTransaction)
	forward(v1, fiber.MethodDelete, "/transactions", s.deleteTransaction)

	// ---- user model preference ----
	forward(v1, fiber.MethodPost, "/user-model-preference", s.createUserModelPreference)
	forward(v1, fiber.MethodGet, "/user-model-preference", s.getUserModelPreference)
	forward(v1, fiber.MethodPatch, "/user-model-preference", s.updateUserModelPreference)
	forward(v1, fiber.MethodDelete, "/user-model-preference", s.deleteUserModelPreference)

	// ---- model rate limit ----
	forward(v1, fiber.MethodPost, "/model-rate-limit", s.createModelRateLimit)
	forward(v1, fiber.MethodGet, "/model-rate-limit", s.getModelRateLimit)
	forward(v1, fiber.MethodPatch, "/model-rate-limit", s.updateModelRateLimit)
	forward(v1, fiber.MethodDelete, "/model-rate-limit", s.deleteModelRateLimit)

	// ---- index/messages ----
	forward(v1, fiber.MethodPost, "/index/messages", s.createIndexMessage)
	forward(v1, fiber.MethodGet, "/index/messages", s.getIndexMessage)
	forward(v1, fiber.MethodPatch, "/index/messages", s.updateIndexMessage)
	forward(v1, fiber.MethodDelete, "/index/messages", s.deleteIndexMessage)

	// ---- media/objects ----
	forward(v1, fiber.MethodPost, "/media/objects", s.createMediaObject)
	forward(v1, fiber.MethodGet, "/media/objects", s.getMediaObject)
	forward(v1, fiber.MethodPatch, "/media/objects", s.updateMediaObject)
	forward(v1, fiber.MethodDelete, "/media/objects", s.deleteMediaObject)

}

// Catatan: object_key MinIO memuat '/' (users/{user_id}/{category}/{yyyy}/{mm}/{media_id}.{ext}),
// jadi PATCH & DELETE memakai wildcard '/media/objects/*' (ambil nilainya lewat c.Params("*")).
