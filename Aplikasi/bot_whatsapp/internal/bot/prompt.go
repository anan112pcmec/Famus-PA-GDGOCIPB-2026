package bot

import (
	"strings"

	"Murot-pa/bot-whatsapp/internal/cache"
)

var (
	PromptMessageClassification string
	PromptPersona               string
	PromptContactClassification string
)

func (b *Bot) GetPersonaPrompt() string {
	u, _ := cache.GlobalUsersDataCache.GetData(b.UserId.String())

	settings := u.GetSettings()

	var Style, Description, Boundaries string
	if settings.IdlePersonaStyle != nil {
		Style = *settings.IdlePersonaStyle
	}

	if settings.IdlePersonaDescription != nil {
		Description = *settings.IdlePersonaDescription
	}

	if settings.IdlePersonaBoundaries != nil {
		Boundaries = *settings.IdlePersonaBoundaries
	}

	return strings.NewReplacer(
		"{{GAYA_USER}}", Style,
		"{{DESKRIPSI_USER}}", Description,
		"{{BATASAN_USER}}", Boundaries,
	).Replace(PromptPersona)
}

func (b *Bot) GetClassificationPrompt() string {
	var ThreatLevel, ChatTypePrompt, TransactionPrompt string

	u, _ := cache.GlobalUsersDataCache.GetData(b.UserId.String())
	prompt := u.GetConstraintPrompt()
	if prompt.ThreatLevelPrompt != nil {
		ThreatLevel = *prompt.ThreatLevelPrompt
	}

	if prompt.ChatTypePrompt != nil {
		ChatTypePrompt = *prompt.ChatTypePrompt
	}

	if prompt.TransactionPrompt != nil {
		TransactionPrompt = *prompt.TransactionPrompt
	}

	return strings.NewReplacer(
		"{{THREAT_LEVEL_PROMPT}}", ThreatLevel,
		"{{CHAT_TYPE_PREFERENCE}}", ChatTypePrompt,
		"{{TRASACTION_PROMPT}}", TransactionPrompt,
	).Replace(PromptPersona)
}

func (b *Bot) GetPromptContactClassification() string {
	return PromptContactClassification
}
