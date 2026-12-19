package server

// Handler 4 endpoint MinIO (bucket media). Isi handler belum dibuat (belum ada query).

import (
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"Murot-pa/core-api/internal/response"
	mIO_models "Murot-pa/core-api/internal/storage/minio/models"
)

// POST /api/v1/media/objects
func (s *Server) createMediaObject(c *fiber.Ctx) error {
	const services string = "CreateMediaObject"

	var m mIO_models.Media
	if err := c.BodyParser(&m); err != nil {
		fmt.Println("Gagal parse data media")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	fmt.Println("Ini data media: ", m)

	status := m.Put(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal memberikan url presigned put media")
	}

	return Response(c, response.NewResponseForm(http.StatusCreated, services, m))
}

// GET /api/v1/media/objects
func (s *Server) getMediaObject(c *fiber.Ctx) error {
	const services string = "GetMediaObject"

	var m mIO_models.Media
	if err := c.BodyParser(&m); err != nil {
		fmt.Println("Gagal parse data media")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	fmt.Println("Ini data media: ", m)

	status := m.Get(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal memberikan url presigned get media")
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, m))
}

// PATCH /api/v1/media/objects
func (s *Server) updateMediaObject(c *fiber.Ctx) error {
	const services string = "UpdateMediaObject"

	var m mIO_models.Media
	if err := c.BodyParser(&m); err != nil {
		fmt.Println("Gagal parse data media")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	fmt.Println("Ini data media: ", m)

	status := m.Remove(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal menghapus media lama")
	}

	status = m.Put(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal memberikan url presigned put media")
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, m))
}

// DELETE /api/v1/media/objects
func (s *Server) deleteMediaObject(c *fiber.Ctx) error {
	const services string = "DeleteMediaObject"

	var m mIO_models.Media
	if err := c.BodyParser(&m); err != nil {
		fmt.Println("Gagal parse data media")
		return Response(c, response.NewResponseForm(http.StatusBadRequest, services, nil))
	}

	fmt.Println("Ini data media: ", m)

	status := m.Remove(c.Context(), s.conn.MO)
	if status != http.StatusOK {
		fmt.Println("Gagal menghapus media")
	}

	return Response(c, response.NewResponseForm(http.StatusOK, services, m))
}
