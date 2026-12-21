package httprouter

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"Murot-pa/bot-whatsapp/internal/bot"
	"Murot-pa/bot-whatsapp/internal/cache"
	"Murot-pa/bot-whatsapp/internal/enums"
	pg "Murot-pa/bot-whatsapp/internal/models/pg"
)

func invalid(code string) error {
	return enums.NewError(http.StatusBadRequest, code, "payload kosong atau bentuknya salah")
}

// parse membaca body JSON. Body disalin karena buffer fiber dipakai ulang.
func parse[T any](c *fiber.Ctx, code string) (T, []byte, error) {
	var v T
	raw := append([]byte(nil), c.Body()...)
	if err := json.Unmarshal(raw, &v); err != nil {
		return v, nil, invalid(code)
	}
	return v, raw, nil
}

func str(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (r router) patchSettings(c *fiber.Ctx) error {
	const code = "settings_tidak_valid"
	in, raw, err := parse[pg.UserSettings](c, code)
	if err != nil || in.UserID == uuid.Nil {
		return invalid(code)
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) (err error) {
		r.m.Cache.Write(id, func(d *cache.UserData) { d.Settings, err = cache.Patch(d.Settings, raw) })
		return err
	})
}

func (r router) patchConstraintPrompt(c *fiber.Ctx) error {
	const code = "prompt_kosong_atau_tidak_valid"
	in, raw, err := parse[pg.UserConstraintPrompt](c, code)
	if err != nil || in.UserID == uuid.Nil ||
		(in.ThreatLevelPrompt == nil && in.ChatTypePrompt == nil && in.TransactionPrompt == nil) {
		return invalid(code)
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) (err error) {
		r.m.Cache.Write(id, func(d *cache.UserData) { d.ConstraintPrompt, err = cache.Patch(d.ConstraintPrompt, raw) })
		return err
	})
}

func exclusion(c *fiber.Ctx, needRelation bool) (pg.PrivacyRelationExclusion, error) {
	const code = "relation_tidak_valid"
	in, _, err := parse[pg.PrivacyRelationExclusion](c, code)
	if err != nil || in.UserID == uuid.Nil || in.ID == nil || (needRelation && str(in.Relation) == "") {
		return in, invalid(code)
	}
	return in, nil
}

func (r router) putExclusion(c *fiber.Ctx) error {
	in, err := exclusion(c, true)
	if err != nil {
		return err
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) error {
		r.m.Cache.Write(id, func(d *cache.UserData) { d.PrivacyExclusions[*in.ID] = in })
		return nil
	})
}

func (r router) deleteExclusion(c *fiber.Ctx) error {
	in, err := exclusion(c, false)
	if err != nil {
		return err
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) error {
		r.m.Cache.Write(id, func(d *cache.UserData) { delete(d.PrivacyExclusions, *in.ID) })
		return nil
	})
}

const codeEntity = "data_entitas_tidak_valid"

func chatEntity(c *fiber.Ctx) (pg.ChatEntities, []byte, error) {
	in, raw, err := parse[pg.ChatEntities](c, codeEntity)
	if err != nil || in.UserID == uuid.Nil || in.ID == uuid.Nil {
		return in, nil, invalid(codeEntity)
	}
	return in, raw, nil
}

func (r router) putChatEntity(c *fiber.Ctx) error {
	in, _, err := chatEntity(c)
	if err != nil || str(in.WaJid) == "" {
		return invalid(codeEntity)
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) error {
		r.m.Cache.Write(id, func(d *cache.UserData) { d.ChatEntities[in.ID.String()] = in })
		return nil
	})
}

func (r router) patchChatEntity(c *fiber.Ctx) error {
	in, raw, err := chatEntity(c)
	if err != nil {
		return err
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) (err error) {
		r.m.Cache.Write(id, func(d *cache.UserData) {
			cur, ok := d.ChatEntities[in.ID.String()]
			if !ok {
				err = enums.NewError(http.StatusUnprocessableEntity, "entitas_tidak_ada_di_cache", "entitas tidak ada di cache")
				return
			}
			d.ChatEntities[in.ID.String()], err = cache.Patch(cur, raw)
		})
		return err
	})
}

func (r router) deleteChatEntity(c *fiber.Ctx) error {
	in, _, err := chatEntity(c)
	if err != nil {
		return err
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) error {
		r.m.Cache.Write(id, func(d *cache.UserData) { delete(d.ChatEntities, in.ID.String()) })
		return nil
	})
}

func schedule(c *fiber.Ctx, code string) (pg.ScheduledChat, []byte, error) {
	in, raw, err := parse[pg.ScheduledChat](c, code)
	if err != nil || in.UserID == uuid.Nil || in.ID == uuid.Nil {
		return in, nil, invalid(code)
	}
	return in, raw, nil
}

func (r router) putSchedule(c *fiber.Ctx) error {
	const code = "jadwal_tidak_valid"
	in, _, err := schedule(c, code)
	if err != nil || str(in.TargetJID) == "" || str(in.MessageText) == "" || in.ScheduledAt == nil {
		return invalid(code)
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) error {
		r.m.Cache.Write(id, func(d *cache.UserData) { d.ScheduledChats[in.ID.String()] = in })
		return nil
	})
}

func (r router) patchSchedule(c *fiber.Ctx) error {
	in, raw, err := schedule(c, "jadwal_tidak_valid")
	if err != nil {
		return err
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) (err error) {
		r.m.Cache.Write(id, func(d *cache.UserData) {
			cur, ok := d.ScheduledChats[in.ID.String()]
			if !ok {
				err = enums.NewError(http.StatusUnprocessableEntity, "bot_gagal_memproses", "jadwal tidak ada di cache")
				return
			}
			d.ScheduledChats[in.ID.String()], err = cache.Patch(cur, raw)
		})
		return err
	})
}

func (r router) deleteSchedule(c *fiber.Ctx) error {
	in, _, err := schedule(c, "id_jadwal_tidak_valid")
	if err != nil {
		return err
	}
	id := in.UserID.String()
	return r.run(c, id, func(_ context.Context, _ *bot.Bot) error {
		r.m.Cache.Write(id, func(d *cache.UserData) { delete(d.ScheduledChats, in.ID.String()) })
		return nil
	})
}

// patchAICredential: key diambil dari body; kalau tidak ada, minta ke core-api.
func (r router) patchAICredential(c *fiber.Ctx) error {
	const code = "key_kosong"
	in, _, err := parse[pg.UserAICredential](c, code)
	if err != nil || in.UserID == uuid.Nil {
		return invalid(code)
	}
	id := in.UserID.String()
	return r.run(c, id, func(ctx context.Context, b *bot.Bot) error {
		cred := in
		if cred.GeminiAPIKeyEnc == nil {
			fetched, err := r.m.Core.AICredential(ctx, id)
			if err != nil {
				return invalid(code)
			}
			cred = fetched
		}
		if err := b.BindGemini(ctx, cred); err != nil {
			return err
		}
		r.m.Cache.Write(id, func(d *cache.UserData) { d.AICredential = cred })
		r.m.Notify(id, enums.EventLLMCredential, map[string]string{"status": "UPDATED"})
		return nil
	})
}

// patchUsers: nomor berubah -> matikan sesi lama. Pairing ulang dari dashboard.
func (r router) patchUsers(c *fiber.Ctx) error {
	const code = "user_id_atau_nomor_baru_kosong"
	var in struct {
		ID          uuid.UUID `json:"id"`
		UserID      uuid.UUID `json:"user_id"`
		PhoneNumber string    `json:"phone_number"`
	}
	if err := json.Unmarshal(c.Body(), &in); err != nil {
		return invalid(code)
	}
	if in.UserID == uuid.Nil {
		in.UserID = in.ID // bentuk pg.Users memakai "id"
	}
	if in.UserID == uuid.Nil || in.PhoneNumber == "" {
		return invalid(code)
	}
	if err := r.m.Unpair(c.UserContext(), in.UserID.String()); err != nil {
		return err
	}
	return c.JSON(fiber.Map{"message": "sesi lama dimatikan", "status": enums.SessionUnpaired})
}
