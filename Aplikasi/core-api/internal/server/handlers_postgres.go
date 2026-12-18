package server

// Handler 52 endpoint PostgreSQL (13 tabel x 4 CRUD). Isi handler belum dibuat (belum ada query).

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/core-api/internal/response"
)

// POST /api/v1/users
// Error: 400 parameter_tidak_valid, 409 email_atau_nomor_sudah_dipakai
func (s *Server) createUser(c *fiber.Ctx) error {
	const services string = "CreateUser"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/users
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUser(c *fiber.Ctx) error {
	const services string = "GetUser"

	id := c.Query("id")
	email := c.Query("email")
	passwordHash := c.Query("password_hash")
	displayName := c.Query("display_name")
	phoneNumber := c.Query("phone_number")
	createdAt := c.Query("created_at")
	updatedAt := c.Query("updated_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _, _, _ = id, email, passwordHash, displayName, phoneNumber, createdAt, updatedAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/users/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 409 email_atau_nomor_sudah_dipakai, 502 bot_gagal_sinkron (jika nomor berubah)
func (s *Server) updateUser(c *fiber.Ctx) error {
	const services string = "UpdateUser"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/users/{id}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUser(c *fiber.Ctx) error {
	const services string = "DeleteUser"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/auth-sessions
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan
func (s *Server) createAuthSession(c *fiber.Ctx) error {
	const services string = "CreateAuthSession"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/auth-sessions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getAuthSession(c *fiber.Ctx) error {
	const services string = "GetAuthSession"
	id := c.Query("id")
	userID := c.Query("user_id")
	ipAddress := c.Query("ip_address")
	createdAt := c.Query("created_at")
	revokedAt := c.Query("revoked_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _ = id, userID, ipAddress, createdAt, revokedAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/auth-sessions/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 409 sesi_sudah_dicabut
func (s *Server) updateAuthSession(c *fiber.Ctx) error {
	const services string = "UpdateAuthSession"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/auth-sessions/{id}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteAuthSession(c *fiber.Ctx) error {
	const services string = "DeleteAuthSession"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/user-ai-credentials
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 key_sudah_ada
func (s *Server) createUserAICredential(c *fiber.Ctx) error {
	const services string = "CreateUserAICredential"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/user-ai-credentials
// Error: 400 parameter_tidak_valid, 403 akses_ditolak (rahasia tidak boleh dibuka), 404 data_tidak_ditemukan
func (s *Server) getUserAICredential(c *fiber.Ctx) error {
	const services string = "GetUserAICredential"
	userID := c.Query("user_id")
	geminiAPIKeyEnc := c.Query("gemini_api_key_enc")
	updatedAt := c.Query("updated_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _ = userID, geminiAPIKeyEnc, updatedAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/user-ai-credentials/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 422 key_ditolak_bot (tidak valid / gagal dekripsi), 502 bot_gagal_sinkron
func (s *Server) updateUserAICredential(c *fiber.Ctx) error {
	const services string = "UpdateUserAICredential"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/user-ai-credentials/{id}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserAICredential(c *fiber.Ctx) error {
	const services string = "DeleteUserAICredential"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/bot-sessions
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 sesi_aktif_sudah_ada (PAIRING/PAIRED)
func (s *Server) createBotSession(c *fiber.Ctx) error {
	const services string = "CreateBotSession"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/bot-sessions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getBotSession(c *fiber.Ctx) error {
	const services string = "GetBotSession"
	id := c.Query("id")
	userID := c.Query("user_id")
	phoneNumber := c.Query("phone_number")
	status := c.Query("status")
	pairingRequestedAt := c.Query("pairing_requested_at")
	pairedAt := c.Query("paired_at")
	endedAt := c.Query("ended_at")
	createdAt := c.Query("created_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _, _, _, _ = id, userID, phoneNumber, status, pairingRequestedAt, pairedAt, endedAt, createdAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/bot-sessions/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 409 perpindahan_status_tidak_valid
func (s *Server) updateBotSession(c *fiber.Ctx) error {
	const services string = "UpdateBotSession"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/bot-sessions/{id}
// Error: 404 data_tidak_ditemukan, 409 sesi_masih_aktif (unpair dulu)
func (s *Server) deleteBotSession(c *fiber.Ctx) error {
	const services string = "DeleteBotSession"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/consent-logs
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan
func (s *Server) createConsentLog(c *fiber.Ctx) error {
	const services string = "CreateConsentLog"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/consent-logs
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getConsentLog(c *fiber.Ctx) error {
	const services string = "GetConsentLog"
	id := c.Query("id")
	userID := c.Query("user_id")
	grated := c.Query("grated")
	changedAt := c.Query("changed_at")
	ipAddress := c.Query("ip_address")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _ = id, userID, grated, changedAt, ipAddress, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/consent-logs/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateConsentLog(c *fiber.Ctx) error {
	const services string = "UpdateConsentLog"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/consent-logs/{id}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteConsentLog(c *fiber.Ctx) error {
	const services string = "DeleteConsentLog"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/user-custom-ai-prompts
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 prompt_sudah_ada
func (s *Server) createUserCustomAIPrompt(c *fiber.Ctx) error {
	const services string = "CreateUserCustomAIPrompt"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/user-custom-ai-prompts
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUserCustomAIPrompt(c *fiber.Ctx) error {
	const services string = "GetUserCustomAIPrompt"
	userID := c.Query("user_id")
	threatLevelPrompt := c.Query("threat_level_prompt")
	chatTypePrompt := c.Query("chat_type_prompt")
	transactionTypePrompt := c.Query("transaction_type_prompt")
	updatedAt := c.Query("updated_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _ = userID, threatLevelPrompt, chatTypePrompt, transactionTypePrompt, updatedAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/user-custom-ai-prompts/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updateUserCustomAIPrompt(c *fiber.Ctx) error {
	const services string = "UpdateUserCustomAIPrompt"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/user-custom-ai-prompts/{id}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserCustomAIPrompt(c *fiber.Ctx) error {
	const services string = "DeleteUserCustomAIPrompt"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/user-settings
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 pengaturan_sudah_ada
func (s *Server) createUserSetting(c *fiber.Ctx) error {
	const services string = "CreateUserSetting"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/user-settings
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUserSetting(c *fiber.Ctx) error {
	const services string = "GetUserSetting"
	userID := c.Query("user_id")
	captureImages := c.Query("capture_images")
	captureDocuments := c.Query("capture_documents")
	captureAudio := c.Query("capture_audio")
	captureVideo := c.Query("capture_video")
	replyWhenOnline := c.Query("reply_when_online")
	autoReplyEnabled := c.Query("auto_reply_enabled")
	idlePersonaDescription := c.Query("idle_persona_description")
	idlePersonaStyle := c.Query("idle_persona_style")
	idlePersonaBoundaries := c.Query("idle_persona_boundaries")
	threatSensitivity := c.Query("threat_sensitivity")
	dashboardPreferences := c.Query("dashboard_preferences")
	createdAt := c.Query("created_at")
	updatedAt := c.Query("updated_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = userID, captureImages, captureDocuments, captureAudio, captureVideo, replyWhenOnline, autoReplyEnabled, idlePersonaDescription, idlePersonaStyle, idlePersonaBoundaries, threatSensitivity, dashboardPreferences, createdAt, updatedAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/user-settings/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updateUserSetting(c *fiber.Ctx) error {
	const services string = "UpdateUserSetting"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/user-settings/{id}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserSetting(c *fiber.Ctx) error {
	const services string = "DeleteUserSetting"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/user-preferred-chat-types
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 preferensi_sudah_ada
func (s *Server) createUserPreferredChatType(c *fiber.Ctx) error {
	const services string = "CreateUserPreferredChatType"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/user-preferred-chat-types
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUserPreferredChatType(c *fiber.Ctx) error {
	const services string = "GetUserPreferredChatType"
	userID := c.Query("user_id")
	chatType := c.Query("chat_type")
	weight := c.Query("weight")
	updatedAt := c.Query("updated_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _ = userID, chatType, weight, updatedAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/user-preferred-chat-types/{id}/{chat_type}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateUserPreferredChatType(c *fiber.Ctx) error {
	const services string = "UpdateUserPreferredChatType"
	id := c.Params("id")
	chatType := c.Params("chat_type")
	_, _ = id, chatType
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/user-preferred-chat-types/{id}/{chat_type}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserPreferredChatType(c *fiber.Ctx) error {
	const services string = "DeleteUserPreferredChatType"
	id := c.Params("id")
	chatType := c.Params("chat_type")
	_, _ = id, chatType
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/user-preferred-relation-types
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 preferensi_sudah_ada
func (s *Server) createUserPreferredRelationType(c *fiber.Ctx) error {
	const services string = "CreateUserPreferredRelationType"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/user-preferred-relation-types
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getUserPreferredRelationType(c *fiber.Ctx) error {
	const services string = "GetUserPreferredRelationType"
	userID := c.Query("user_id")
	relationType := c.Query("relation_type")
	weight := c.Query("weight")
	updatedAt := c.Query("updated_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _ = userID, relationType, weight, updatedAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/user-preferred-relation-types/{id}/{relation_label}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateUserPreferredRelationType(c *fiber.Ctx) error {
	const services string = "UpdateUserPreferredRelationType"
	id := c.Params("id")
	relationLabel := c.Params("relation_label")
	_, _ = id, relationLabel
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/user-preferred-relation-types/{id}/{relation_label}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteUserPreferredRelationType(c *fiber.Ctx) error {
	const services string = "DeleteUserPreferredRelationType"
	id := c.Params("id")
	relationLabel := c.Params("relation_label")
	_, _ = id, relationLabel
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/privacy-relation-exclusions
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 pengecualian_sudah_ada, 502 bot_gagal_sinkron
func (s *Server) createPrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "CreatePrivacyRelationExclusion"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/privacy-relation-exclusions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getPrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "GetPrivacyRelationExclusion"
	userID := c.Query("user_id")
	relation := c.Query("relation")
	createdAt := c.Query("created_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _ = userID, relation, createdAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/privacy-relation-exclusions/{id}/{relation_label}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updatePrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "UpdatePrivacyRelationExclusion"
	id := c.Params("id")
	relationLabel := c.Params("relation_label")
	_, _ = id, relationLabel
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/privacy-relation-exclusions/{id}/{relation_label}
// Error: 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) deletePrivacyRelationExclusion(c *fiber.Ctx) error {
	const services string = "DeletePrivacyRelationExclusion"
	id := c.Params("id")
	relationLabel := c.Params("relation_label")
	_, _ = id, relationLabel
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/chat-entities
// Error: 400 parameter_tidak_valid, 404 user_tidak_ditemukan, 409 wa_jid_sudah_ada, 502 bot_gagal_sinkron
func (s *Server) createChatEntity(c *fiber.Ctx) error {
	const services string = "CreateChatEntity"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/chat-entities
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getChatEntity(c *fiber.Ctx) error {
	const services string = "GetChatEntity"
	id := c.Query("id")
	userID := c.Query("user_id")
	waJID := c.Query("wa_jid")
	kind := c.Query("kind")
	displayName := c.Query("display_name")
	relation := c.Query("relation")
	classifiedAt := c.Query("classified_at")
	nomor := c.Query("nomor")
	awasi := c.Query("awasi")
	classifiedBy := c.Query("classified_by")
	createdAt := c.Query("created_at")
	updatedAt := c.Query("updated_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _, _, _, _, _, _, _, _ = id, userID, waJID, kind, displayName, relation, classifiedAt, nomor, awasi, classifiedBy, createdAt, updatedAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/chat-entities/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updateChatEntity(c *fiber.Ctx) error {
	const services string = "UpdateChatEntity"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/chat-entities/{id}
// Error: 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) deleteChatEntity(c *fiber.Ctx) error {
	const services string = "DeleteChatEntity"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/scheduled-chats
// Error: 400 parameter_tidak_valid (waktu/hari/pesan salah), 404 user_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) createScheduledChat(c *fiber.Ctx) error {
	const services string = "CreateScheduledChat"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/scheduled-chats
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getScheduledChat(c *fiber.Ctx) error {
	const services string = "GetScheduledChat"
	id := c.Query("id")
	userID := c.Query("user_id")
	targetJID := c.Query("target_jid")
	targetKind := c.Query("target_kind")
	messageText := c.Query("message_text")
	scheduledAt := c.Query("scheduled_at")
	hari := c.Query("hari")
	lastTakedAt := c.Query("last_taked_at")
	nomor := c.Query("nomor")
	createdAt := c.Query("created_at")
	updatedAt := c.Query("updated_at")
	displayName := c.Query("display_name")
	relation := c.Query("relation")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = id, userID, targetJID, targetKind, messageText, scheduledAt, hari, lastTakedAt, nomor, createdAt, updatedAt, displayName, relation, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/scheduled-chats/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) updateScheduledChat(c *fiber.Ctx) error {
	const services string = "UpdateScheduledChat"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/scheduled-chats/{id}
// Error: 404 data_tidak_ditemukan, 502 bot_gagal_sinkron
func (s *Server) deleteScheduledChat(c *fiber.Ctx) error {
	const services string = "DeleteScheduledChat"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// POST /api/v1/transactions
// Error: 400 parameter_tidak_valid (nominal/jenis salah), 404 user_tidak_ditemukan, 409 transaksi_sudah_tercatat
func (s *Server) createTransaction(c *fiber.Ctx) error {
	const services string = "CreateTransaction"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/transactions
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) getTransaction(c *fiber.Ctx) error {
	const services string = "GetTransaction"
	id := c.Query("id")
	userID := c.Query("user_id")
	txType := c.Query("type")
	amount := c.Query("amount")
	currency := c.Query("currency")
	transactionDate := c.Query("transaction_date")
	counterparty := c.Query("counterparty")
	description := c.Query("description")
	sourceMessageID := c.Query("source_message_id")
	sourceMediaID := c.Query("source_media_id")
	createdAt := c.Query("created_at")
	updatedAt := c.Query("updated_at")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _, _, _, _, _, _, _, _ = id, userID, txType, amount, currency, transactionDate, counterparty, description, sourceMessageID, sourceMediaID, createdAt, updatedAt, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/transactions/{id}
// Error: 400 parameter_tidak_valid, 404 data_tidak_ditemukan
func (s *Server) updateTransaction(c *fiber.Ctx) error {
	const services string = "UpdateTransaction"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/transactions/{id}
// Error: 404 data_tidak_ditemukan
func (s *Server) deleteTransaction(c *fiber.Ctx) error {
	const services string = "DeleteTransaction"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}
