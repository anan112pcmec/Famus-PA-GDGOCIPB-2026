// Package httprouter = HTTP internal (core-api -> bot).
package httprouter

import (
	"context"
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"Murot-pa/bot-whatsapp/internal/bot"
	"Murot-pa/bot-whatsapp/internal/enums"
)

type router struct{ m *bot.Manager }

func New(m *bot.Manager) *fiber.App {
	app := fiber.New(fiber.Config{AppName: "Murot-pa bot (internal)", ErrorHandler: errorHandler})
	app.Use(recover.New(), logger.New())
	app.Get("/health", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })

	v1 := app.Group("/api/v1")

	r := router{m}
	v1.Patch("/user-settings", r.patchSettings)
	v1.Patch("/user-constraint-prompt", r.patchConstraintPrompt)
	v1.Put("/privacy_relation-exclusions", r.putExclusion)
	v1.Delete("/privacy_relation-exclusions", r.deleteExclusion)
	v1.Put("/chat-entities", r.putChatEntity)
	v1.Patch("/chat-entities", r.patchChatEntity)
	v1.Delete("/chat-entities", r.deleteChatEntity)
	v1.Put("/scheduled-chats", r.putSchedule)
	v1.Patch("/scheduled-chats", r.patchSchedule)
	v1.Delete("/scheduled-chats", r.deleteSchedule)
	v1.Patch("/user_ai_credential", r.patchAICredential)
	v1.Patch("/users", r.patchUsers)
	return app
}

func errorHandler(c *fiber.Ctx, err error) error {
	var e *enums.Error
	if errors.As(err, &e) {
		return c.Status(e.Status).JSON(e)
	}
	status := http.StatusInternalServerError
	var fe *fiber.Error
	if errors.As(err, &fe) {
		status = fe.Code
	}
	return c.Status(status).JSON(enums.NewError(status, "gagal", err.Error()))
}

// run menjalankan fn di goroutine bot, lalu balas 200.
func (r router) run(c *fiber.Ctx, userID string, fn func(context.Context, *bot.Bot) error) error {
	if err := r.m.Do(c.UserContext(), userID, fn); err != nil {
		return err
	}
	return c.JSON(fiber.Map{"message": "berhasil"})
}
