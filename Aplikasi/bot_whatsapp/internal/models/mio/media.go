package mIO_models

// Media = parameter + hasil untuk endpoint /media/objects.
// PresignedPutUrl / MediaUrl berupa string URL (sebelumnya *url.URL yang di-JSON
// menjadi objek struct, bukan URL yang bisa langsung dipakai client).
type Media struct {
	UserId          *string `json:"user_id"`
	Category        *string `json:"category"`
	MessageId       *string `json:"message_id"`
	Extension       *string `json:"extension"`
	PresignedPutUrl *string `json:"presigned_url,omitempty"`
	MediaUrl        *string `json:"media_url,omitempty"`
}

func (m *Media) GenerateKey() string {
	return *m.UserId + "/" + *m.Category + "/" + *m.MessageId + *m.Extension
}
