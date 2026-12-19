package server

// Handler 4 endpoint Meilisearch (indeks messages). Isi handler belum dibuat (belum ada query).

import (
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/core-api/helper"
	"Murot-pa/core-api/internal/response"
	ms_models "Murot-pa/core-api/internal/storage/meilisearch/models"
)

// POST /api/v1/index/messages
// Error: 400 parameter_tidak_valid (dokumen/batch kosong atau salah), 403 akses_ditolak (izin sesi/pengguna), 409 pesan_sudah_terindeks
func (s *Server) createIndexMessage(c *fiber.Ctx) error {
	const services string = "CreateIndexMessage"
	var data ms_models.Message
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data Message: ", data)
	status := data.Create(c.Context(), s.conn.MS)
	if status != http.StatusOK {
		fmt.Println("Gagal memasukan data message ke dalam index message")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// GET /api/v1/index/messages
// Error: 400 parameter_tidak_valid (query/filter salah), 404 pesan_tidak_ditemukan
func (s *Server) getIndexMessage(c *fiber.Ctx) error {
	const services string = "GetIndexMessage"

	uid := c.QueryInt("user_id", 0)

	data := ms_models.Message{
		ID:               helper.StringOrNil(c.Query("id")),
		UserID:           &uid,
		WAMessageID:      helper.StringOrNil(c.Query("wa_message_id")),
		SessionID:        helper.StringOrNil(c.Query("session_id")),
		ChatJID:          helper.StringOrNil(c.Query("chat_jid")),
		ChatEntitiesID:   helper.StringOrNil(c.Query("chat_entities_id")),
		ChatName:         helper.StringOrNil(c.Query("chat_name")),
		Kind:             helper.StringOrNil(c.Query("kind")),
		Relation:         helper.StringOrNil(c.Query("relation")),
		SenderJID:        helper.StringOrNil(c.Query("sender_jid")),
		SenderName:       helper.StringOrNil(c.Query("sender_name")),
		Nomor:            helper.StringOrNil(c.Query("nomor")),
		IsFromMe:         helper.BoolOrNil(c.Query("is_from_me")),
		IsBotReply:       helper.BoolOrNil(c.Query("is_bot_reply")),
		Text:             helper.StringOrNil(c.Query("text")),
		ChatType:         helper.StringOrNil(c.Query("chat_type")),
		Urgency:          helper.StringOrNil(c.Query("urgency")),
		ProductiveReason: helper.StringOrNil(c.Query("productive_reason")),
		HasMedia:         helper.BoolOrNil(c.Query("has_media")),
		Media:            helper.ArrayMessageMediaOrNil(c.Query("media")),
		TransactionID:    helper.StringOrNil(c.Query("transaction_id")),
		Seen:             helper.BoolOrNil(c.Query("seen")),
		EditedAt:         helper.StringOrNil(c.Query("edited_at")),
		CreatedAt:        helper.StringOrNil(c.Query("created_at")),
	}
	fmt.Println("Data Message: ", data)
	limit := c.QueryInt("limit", 0)
	fmt.Println("Limit: ", limit)
	status, res := data.Read(c.Context(), s.conn.MS, int64(limit))
	if status != http.StatusOK {
		fmt.Println("Gagal mendapatkan data message")
	}
	return Response(c, response.NewResponseForm(status, services, res))
}

// PATCH /api/v1/index/messages
// Error: 400 parameter_tidak_valid, 404 pesan_tidak_ditemukan
func (s *Server) updateIndexMessage(c *fiber.Ctx) error {
	const services string = "UpdateIndexMessage"
	var data ms_models.Message
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data Message: ", data)
	status := data.Update(c.Context(), s.conn.MS)
	if status != http.StatusOK {
		fmt.Println("Gagal update data message ke dalam index message")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}

// DELETE /api/v1/index/messages
// Error: 404 pesan_tidak_ditemukan (bot menganggap selesai)
func (s *Server) deleteIndexMessage(c *fiber.Ctx) error {
	const services string = "DeleteIndexMessage"
	var data ms_models.Message
	if err := c.BodyParser(&data); err != nil {
		fmt.Println("Error: ", err)
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}
	fmt.Println("Data Message: ", data)
	status := data.Delete(c.Context(), s.conn.MS)
	if status != http.StatusOK {
		fmt.Println("Gagal delete data message ke dalam index message")
	}
	return Response(c, response.NewResponseForm(status, services, nil))
}
