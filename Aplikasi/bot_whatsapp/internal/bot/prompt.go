package bot

import "strings"

var (
	PromptKlasifikasi string
	PromptPersona     string
)

type PersonaPrompt struct {
	Style       string
	Boundaries  string
	Description string
}

func MergePersonaPrompt(p PersonaPrompt) string {
	return strings.NewReplacer(
		"{{GAYA_USER}}", p.Style,
		"{{DESKRIPSI_USER}}", p.Description,
		"{{BATASAN_USER}}", p.Boundaries,
	).Replace(PromptPersona)
}

type ClassificationPrompt struct {
	ThreatLevel        string
	ChatTypePreference string
	Transaction        string
}

func MergeClassificationPrompt(p ClassificationPrompt) string {
	return strings.NewReplacer(
		"{{THREAT_LEVEL_PROMPT}}", p.ThreatLevel,
		"{{CHAT_TYPE_PREFERENCE}}", p.ChatTypePreference,
		"{{TRASACTION_PROMPT}}", p.Transaction,
	).Replace(PromptKlasifikasi)
}
