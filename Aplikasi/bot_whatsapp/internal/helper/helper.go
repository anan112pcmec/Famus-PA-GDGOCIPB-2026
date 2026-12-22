package helper

import (
	"Murot-pa/bot-whatsapp/internal/enums"
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

func Invalid(code string) error {
	return enums.NewError(http.StatusBadRequest, code, "payload kosong atau bentuknya salah")
}

// parse membaca body JSON. Body disalin karena buffer fiber dipakai ulang.
func Parse[T any](c *fiber.Ctx, code string) (T, []byte, error) {
	var v T
	raw := append([]byte(nil), c.Body()...)
	if err := json.Unmarshal(raw, &v); err != nil {
		return v, nil, invalid(code)
	}
	return v, raw, nil
}

func Str(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
