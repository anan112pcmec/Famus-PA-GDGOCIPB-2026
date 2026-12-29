package httprouter

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

func forward(r fiber.Router, method, prefix string, h fiber.Handler) {
	r.Add(method, prefix, h)
	r.Add(method, prefix+"/*", h)
}

func (h *HttpRouter) registerRoutes(ctx context.Context, v1 fiber.Router) {
	// 1. PATCH /user-settings
	forward(v1, fiber.MethodPatch, "/user-settings", h.patchUserSettings)

	// 2. PATCH /user-constraint-prompt
	forward(v1, fiber.MethodPatch, "/user-custom-ai-prompts", h.patchUserConstraintPrompt)

	// 3. PUT /privacy-relation-exclusions
	forward(v1, fiber.MethodPut, "/privacy-relation-exclusions", h.putPrivacyRelationExclusion)

	// 4. DELETE /privacy-relation-exclusions
	forward(v1, fiber.MethodDelete, "/privacy-relation-exclusions", h.deletePrivacyRelationExclusion)

	// 5. PUT /chat-entities
	forward(v1, fiber.MethodPut, "/chat-entities", h.putChatEntities)

	// 6. PATCH /chat-entities
	forward(v1, fiber.MethodPatch, "/chat-entities", h.patchChatEntities)

	// 7. DELETE /chat-entities
	forward(v1, fiber.MethodDelete, "/chat-entities", h.deleteChatEntities)

	// 8. PUT /scheduled-chats
	forward(v1, fiber.MethodPut, "/scheduled-chats", h.putScheduledChats)

	// 9. PATCH /scheduled-chats
	forward(v1, fiber.MethodPatch, "/scheduled-chats", h.patchScheduledChats)

	// 10. DELETE /scheduled-chats
	forward(v1, fiber.MethodDelete, "/scheduled-chats", h.deleteScheduledChats)

	// 11. PATCH /user-ai-credential
	forward(v1, fiber.MethodPatch, "/user-ai-credential", h.patchUserAICredential)

	// 12. PATCH /users
	forward(v1, fiber.MethodPatch, "/users", h.patchUsers)

	// 13. DELETE /users
	forward(v1, fiber.MethodDelete, "/users", h.deleteUsers)

	// 14. PUT /model-rate-limit
	forward(v1, fiber.MethodPut, "/model-rate-limit", h.putModelRateLimit)

	// 15. DELETE /model-rate-limit
	forward(v1, fiber.MethodDelete, "/model-rate-limit", h.deleteModelRateLimit)

	// 16. PATCH /model-rate-limit
	forward(v1, fiber.MethodPatch, "/model-rate-limit", h.patchModelRateLimit)

	// 17. PATCH /user-model-preference
	forward(v1, fiber.MethodPatch, "/user-model-preference", h.patchUserModelPreference)
}
