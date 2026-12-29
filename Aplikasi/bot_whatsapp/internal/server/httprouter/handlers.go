package httprouter

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/response"
	pg_models "Murot-pa/bot-whatsapp/internal/storage/postgres/models"
)

func (h *HttpRouter) patchUserSettings(c *fiber.Ctx) error {
	const services string = "PatchUserSettings"

	var req pg_models.UserSettings
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	} // Lakukan validasi dulu pada user id
	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())

	if s != http.StatusOK {

		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.UpdateSettings(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
} // ini contoh yang udh gw implementasiin

func (h *HttpRouter) patchUserConstraintPrompt(c *fiber.Ctx) error {
	const services string = "PatchUserConstraintPrompt"

	var req pg_models.UserConstraintPrompt
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.UpdateUserConstraintPrompt(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (h *HttpRouter) putPrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "PutPrivacyRelationExclusion"

	var req pg_models.PrivacyRelationExclusion
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil || req.ID == nil || *req.ID == 0 {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.PutPrivacyExclusion(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (h *HttpRouter) deletePrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "DeletePrivacyRelationExclusion"

	var req pg_models.PrivacyRelationExclusion
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil || req.Relation == nil || strings.TrimSpace(*req.Relation) == "" {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		log.Printf("[%s] gagal ambil cache user_id=%s status=%d", services, req.UserID, s)
		return Response(c, response.NewResponseForm(s, services, nil))
	}
	if d == nil {
		return Response(c, response.NewResponseForm(http.StatusNotFound, services, nil))
	}

	if hs := d.DeletePrivacyExclusion(*req.Relation); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (h *HttpRouter) putChatEntities(c *fiber.Ctx) error {
	const services string = "PutChatEntities"

	var req pg_models.ChatEntities
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil || req.ID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.PutChatEntities(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (h *HttpRouter) patchChatEntities(c *fiber.Ctx) error {
	const services string = "PatchChatEntities"

	var req pg_models.ChatEntities
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil || req.ID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.UpdateChatEntities(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (h *HttpRouter) deleteChatEntities(c *fiber.Ctx) error {
	const services string = "DeleteChatEntities"

	var req pg_models.ChatEntities
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil || req.ID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.DeleteChatEntities(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (h *HttpRouter) putScheduledChats(c *fiber.Ctx) error {
	const services string = "PutScheduledChats"

	var req pg_models.ScheduledChat
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil || req.ID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.PutScheduledChat(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (h *HttpRouter) patchScheduledChats(c *fiber.Ctx) error {
	const services string = "PatchScheduledChats"

	var req pg_models.ScheduledChat
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil || req.ID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.UpdateScheduledChat(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

func (h *HttpRouter) deleteScheduledChats(c *fiber.Ctx) error {
	const services string = "DeleteScheduledChats"

	var req pg_models.ScheduledChat
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil || req.ID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.DeleteScheduledChat(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// patchAICredential: key diambil dari body; kalau tidak ada, minta ke core-api.
func (h *HttpRouter) patchUserAICredential(c *fiber.Ctx) error {
	const services string = "PatchUserAICredential"

	var req pg_models.UserAICredential[string]
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.UpdateAICredential(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// patchUsers: nomor berubah -> matikan sesi lama. Pairing ulang dari dashboard.
func (h *HttpRouter) patchUsers(c *fiber.Ctx) error {
	const services string = "PatchUsers"

	var req pg_models.Users
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.ID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.ID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.UpdateUsers(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// DELETE /users: user dihapus di tengah sesi.
func (h *HttpRouter) deleteUsers(c *fiber.Ctx) error {
	const services string = "DeleteUsers"

	var req pg_models.Users
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.ID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.ID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.DeleteUsers(req.ID); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// PUT /model_rate_limit
func (h *HttpRouter) putModelRateLimit(c *fiber.Ctx) error {
	const services string = "PutModelRateLimit"

	var req pg_models.ModelRateLimit
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.Model == nil || req.Tier == nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	if addStatus := cache.GlobalModelRateLimitCache.Add(&req); addStatus != http.StatusOK {
		return Response(c, response.NewResponseForm(addStatus, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// PATCH /model_rate_limit
func (h *HttpRouter) patchModelRateLimit(c *fiber.Ctx) error {
	const services string = "PatchModelRateLimit"

	var req pg_models.ModelRateLimit
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.Model == nil || req.Tier == nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	entry, s := cache.GlobalModelRateLimitCache.GetData(*req.Model, *req.Tier)
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := entry.UpdateModelRateLimit(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// DELETE /model_rate_limit
func (h *HttpRouter) deleteModelRateLimit(c *fiber.Ctx) error {
	const services string = "DeleteModelRateLimit"

	var req pg_models.ModelRateLimit
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.Model == nil || req.Tier == nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	entry, s := cache.GlobalModelRateLimitCache.GetData(*req.Model, *req.Tier)
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := entry.DeleteModelRateLimit(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}

// PATCH /user_model_preference
func (h *HttpRouter) patchUserModelPreference(c *fiber.Ctx) error {
	const services string = "PatchUserModelPreference"

	var req pg_models.UserModelPreference
	if err := c.BodyParser(&req); err != nil {
		log.Println("ini error:", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	log.Println("ini datanya:", req)

	if req.UserID == uuid.Nil {
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	d, s := cache.GlobalUsersDataCache.GetData(req.UserID.String())
	if s != http.StatusOK {
		fmt.Println("Gagal mendapatkan data cache bot tidak ada")
		return Response(c, response.NewResponseForm(s, services, nil))
	}

	if hs := d.UpdateModelPreference(&req); hs != http.StatusOK {
		return Response(c, response.NewResponseForm(hs, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, nil))
}
