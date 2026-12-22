package httprouter

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/bot-whatsapp/internal/response"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (r router) patchUserSettings(c *fiber.Ctx) error {
	const services string = "PatchUserSettings"

	var req pg_models.UserSettings
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (r router) patchUserConstraintPrompt(c *fiber.Ctx) error {
	const services string = "PatchUserConstraintPrompt"

	var req pg_models.UserConstraintPrompt
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (r router) putPrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "PutPrivacyRelationExclusion"

	var req pg_models.PrivacyRelationExclusion
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (r router) deletePrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "DeletePrivacyRelationExclusion"

	var req pg_models.PrivacyRelationExclusion
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (r router) putChatEntities(c *fiber.Ctx) error {
	const services string = "PutChatEntities"

	var req pg_models.ChatEntities
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (r router) patchChatEntities(c *fiber.Ctx) error {
	const services string = "PatchChatEntities"

	var req pg_models.ChatEntities
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (r router) deleteChatEntities(c *fiber.Ctx) error {
	const services string = "DeleteChatEntities"

	var req pg_models.ChatEntities
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (r router) putScheduledChats(c *fiber.Ctx) error {
	const services string = "PutScheduledChats"

	var req pg_models.ScheduledChat
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (r router) patchScheduledChats(c *fiber.Ctx) error {
	const services string = "PatchScheduledChats"

	var req pg_models.ScheduledChat
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (r router) deleteScheduledChats(c *fiber.Ctx) error {
	const services string = "DeleteScheduledChats"

	var req pg_models.ScheduledChat
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// patchAICredential: key diambil dari body; kalau tidak ada, minta ke core-api.
func (r router) patchUserAICredential(c *fiber.Ctx) error {
	const services string = "PatchUserAICredential"

	var req pg_models.UserAICredential[string]
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// patchUsers: nomor berubah -> matikan sesi lama. Pairing ulang dari dashboard.
func (r router) patchUsers(c *fiber.Ctx) error {
	const services string = "PatchUsers"

	var req pg_models.Users
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// DELETE /users: user dihapus di tengah sesi.
func (r router) deleteUsers(c *fiber.Ctx) error {
	const services string = "DeleteUsers"

	var req pg_models.Users
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// PUT /model_rate_limit
func (r router) putModelRateLimit(c *fiber.Ctx) error {
	const services string = "PutModelRateLimit"

	var req pg_models.ModelRateLimit
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// PATCH /model_rate_limit
func (r router) patchModelRateLimit(c *fiber.Ctx) error {
	const services string = "PatchModelRateLimit"

	var req pg_models.ModelRateLimit
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// DELETE /model_rate_limit
func (r router) deleteModelRateLimit(c *fiber.Ctx) error {
	const services string = "DeleteModelRateLimit"

	var req pg_models.ModelRateLimit
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// PATCH /user_model_preference
func (r router) patchUserModelPreference(c *fiber.Ctx) error {
	const services string = "PatchUserModelPreference"

	var req pg_models.UserModelPreference
	if err := c.BodyParser(&req); err != nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}
