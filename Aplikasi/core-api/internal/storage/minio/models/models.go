package mIO_models

import (
	"strings"

	models_enums "Murot-pa/core-api/internal/enums"
)

// Media = parameter + hasil untuk endpoint /media/objects.
// PresignedPutUrl / MediaUrl berupa string URL (sebelumnya *url.URL yang di-JSON
// menjadi objek struct, bukan URL yang bisa langsung dipakai client).
type Media struct {
	UserId          *string `json:"user_id"`
	Category        *string `json:"category"`
	MessageId       *string `json:"message_id"`
	Extension       *string `json:"extension"`
	PresignedPutUrl string  `json:"presigned_url,omitempty"`
	MediaUrl        string  `json:"media_url,omitempty"`
}

func (m *Media) GenerateKey() string {
	return *m.UserId + "/" + *m.Category + "/" + *m.MessageId + *m.Extension
}

// Valid merapikan input (trim, kategori huruf besar, ekstensi huruf kecil dengan awalan ".")
// lalu memeriksa kelengkapan + kategori + ekstensi yang diizinkan.
func (m *Media) Valid() bool {
	if m.UserId == nil || m.Category == nil || m.MessageId == nil || m.Extension == nil {
		return false
	}

	userID := strings.TrimSpace(*m.UserId)
	messageID := strings.TrimSpace(*m.MessageId)
	category := strings.ToUpper(strings.TrimSpace(*m.Category))
	ext := strings.ToLower(strings.TrimSpace(*m.Extension))
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}

	if userID == "" || messageID == "" {
		return false
	}
	// '/' dan '\' ditolak supaya key objek tidak bisa "keluar" dari folder user/kategori.
	if strings.ContainsAny(userID, `/\`) || strings.ContainsAny(messageID, `/\`) {
		return false
	}
	if !models_enums.MediaCategoryCheck(category) || !IsAllowedMedia(ext) {
		return false
	}

	m.UserId, m.MessageId, m.Category, m.Extension = &userID, &messageID, &category, &ext
	return true
}
