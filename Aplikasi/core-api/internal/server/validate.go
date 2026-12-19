package server

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// invalidUUIDQuery true kalau salah satu query (yang diisi) bukan UUID yang valid.
// Tanpa pengecekan ini, helper.ParseUUIDOrNil mengubah UUID rusak jadi uuid.Nil,
// filternya hilang, dan GET mengembalikan SEMUA baris tabel.
func invalidUUIDQuery(c *fiber.Ctx, keys ...string) bool {
	for _, k := range keys {
		v := strings.TrimSpace(c.Query(k))
		if v == "" {
			continue
		}
		if _, err := uuid.Parse(v); err != nil {
			return true
		}
	}
	return false
}

// parseUUIDPtr mengembalikan nil untuk string kosong / UUID tidak valid (untuk kolom uuid yang nullable).
func parseUUIDPtr(raw string) *uuid.UUID {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil {
		return nil
	}
	return &id
}
