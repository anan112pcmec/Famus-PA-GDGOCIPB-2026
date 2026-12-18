package server

// Handler 4 endpoint Meilisearch (indeks messages). Isi handler belum dibuat (belum ada query).

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/core-api/internal/response"
)

// POST /api/v1/index/messages
// Error: 400 parameter_tidak_valid (dokumen/batch kosong atau salah), 403 akses_ditolak (izin sesi/pengguna), 409 pesan_sudah_terindeks
func (s *Server) createIndexMessage(c *fiber.Ctx) error {
	const services string = "CreateIndexMessage"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/index/messages
// Error: 400 parameter_tidak_valid (query/filter salah), 404 pesan_tidak_ditemukan
func (s *Server) getIndexMessage(c *fiber.Ctx) error {
	const services string = "GetIndexMessage"
	id := c.Query("id")
	userID := c.Query("user_id")
	sessionID := c.Query("session_id")
	chatEntitiesID := c.Query("chat_entities_id")
	waMessageID := c.Query("wa_message_id")
	chatJID := c.Query("chat_jid")
	chatName := c.Query("chat_name")
	senderJID := c.Query("sender_jid")
	senderName := c.Query("sender_name")
	nomor := c.Query("nomor")
	isFromMe := c.Query("is_from_me")
	isBotReply := c.Query("is_bot_reply")
	productiveReason := c.Query("productive_reason")
	editedAt := c.Query("edited_at")
	text := c.Query("text")
	kind := c.Query("kind")
	relation := c.Query("relation")
	chatType := c.Query("chat_type")
	urgency := c.Query("urgency")
	hasMedia := c.Query("has_media")
	media := c.Query("media")
	createdAt := c.Query("created_at")
	seen := c.Query("seen")
	transactionID := c.Query("transaction_id")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = id, userID, sessionID, chatEntitiesID, waMessageID, chatJID, chatName, senderJID, senderName, nomor, isFromMe, isBotReply, productiveReason, editedAt, text, kind, relation, chatType, urgency, hasMedia, media, createdAt, seen, transactionID, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/index/messages/{id}
// Error: 400 parameter_tidak_valid, 404 pesan_tidak_ditemukan
func (s *Server) updateIndexMessage(c *fiber.Ctx) error {
	const services string = "UpdateIndexMessage"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/index/messages/{id}
// Error: 404 pesan_tidak_ditemukan (bot menganggap selesai)
func (s *Server) deleteIndexMessage(c *fiber.Ctx) error {
	const services string = "DeleteIndexMessage"
	id := c.Params("id")
	_ = id
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}
