package server

// Handler 4 endpoint MinIO (bucket media).

import (
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/core-api/helper"
	"Murot-pa/core-api/internal/response"
	mIO_models "Murot-pa/core-api/internal/storage/minio/models"
)

// parseMedia mengisi Media dari body JSON; kalau body kosong (mis. GET) diambil dari query string.
func parseMedia(c *fiber.Ctx, m *mIO_models.Media) error {
	if len(c.Body()) > 0 {
		return c.BodyParser(m)
	}
	m.UserId = helper.StringOrNil(c.Query("user_id"))
	m.Category = helper.StringOrNil(c.Query("category"))
	m.MessageId = helper.StringOrNil(c.Query("message_id"))
	m.Extension = helper.StringOrNil(c.Query("extension"))
	return nil
}

// POST /api/v1/media/objects
func (s *Server) createMediaObject(c *fiber.Ctx) error {
	const services string = "CreateMediaObject"

	var m mIO_models.Media
	if err := parseMedia(c, &m); err != nil {
		fmt.Println("Gagal parse data media")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	fmt.Println("Ini data media: ", m)

	status := m.Put(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal memberikan url presigned put media")
		return Response(c, response.NewResponseForm(status, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusCreated, services, m))
}

// GET /api/v1/media/objects
func (s *Server) getMediaObject(c *fiber.Ctx) error {
	const services string = "GetMediaObject"

	var m mIO_models.Media
	if err := parseMedia(c, &m); err != nil {
		fmt.Println("Gagal parse data media")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	fmt.Println("Ini data media: ", m)

	status := m.Get(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal memberikan url presigned get media")
		return Response(c, response.NewResponseForm(status, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, m))
}

// PATCH /api/v1/media/objects
func (s *Server) updateMediaObject(c *fiber.Ctx) error {
	const services string = "UpdateMediaObject"

	var m mIO_models.Media
	if err := parseMedia(c, &m); err != nil {
		fmt.Println("Gagal parse data media")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	fmt.Println("Ini data media: ", m)

	status := m.Remove(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal menghapus media lama")
		return Response(c, response.NewResponseForm(status, services, nil))
	}

	status = m.Put(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal memberikan url presigned put media")
		return Response(c, response.NewResponseForm(status, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, m))
}

// DELETE /api/v1/media/objects
func (s *Server) deleteMediaObject(c *fiber.Ctx) error {
	const services string = "DeleteMediaObject"

	var m mIO_models.Media
	if err := parseMedia(c, &m); err != nil {
		fmt.Println("Gagal parse data media")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	fmt.Println("Ini data media: ", m)

	status := m.Remove(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal menghapus media")
		return Response(c, response.NewResponseForm(status, services, nil))
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, m))
}
