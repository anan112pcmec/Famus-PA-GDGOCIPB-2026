package bot

import (
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
)

type Bot struct {
	Client               *whatsmeow.Client
	PhoneNumber          string
	TextOnlyMessage      []*waE2E.Message
	TextWithMediaMessage []*waE2E.Message
	RespondChat          []*waE2E.Message
}
