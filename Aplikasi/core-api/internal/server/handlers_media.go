package server

// Handler 4 endpoint MinIO (bucket media). Isi handler belum dibuat (belum ada query).

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/core-api/internal/response"
)

// POST /api/v1/media/objects
// Error: 400 parameter_tidak_valid (file/kategori kosong), 403 izin_media_nonaktif, 413 file_terlalu_besar, 415 tipe_file_tidak_didukung
func (s *Server) createMediaObject(c *fiber.Ctx) error {
	const services string = "CreateMediaObject"
	return Response(c, response.NewResponseForm(http.StatusCreated, services, "berhasil", nil))
}

// GET /api/v1/media/objects
// Error: 400 parameter_tidak_valid (object_key salah), 404 objek_tidak_ditemukan
func (s *Server) getMediaObject(c *fiber.Ctx) error {
	const services string = "GetMediaObject"
	userID := c.Query("user_id")
	category := c.Query("category")
	messageID := c.Query("message_id")
	ext := c.Query("ext")
	objectKey := c.Query("object_key")
	limit := c.QueryInt("limit", 0)
	_, _, _, _, _, _ = userID, category, messageID, ext, objectKey, limit
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// PATCH /api/v1/media/objects/{object_key}
// Error: 400 parameter_tidak_valid, 404 objek_tidak_ditemukan
func (s *Server) updateMediaObject(c *fiber.Ctx) error {
	const services string = "UpdateMediaObject"
	objectKey := c.Params("object_key")
	_ = objectKey
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}

// DELETE /api/v1/media/objects/{object_key}
// Error: 404 objek_tidak_ditemukan
func (s *Server) deleteMediaObject(c *fiber.Ctx) error {
	const services string = "DeleteMediaObject"
	objectKey := c.Params("object_key")
	_ = objectKey
	return Response(c, response.NewResponseForm(http.StatusOK, services, "berhasil", nil))
}
