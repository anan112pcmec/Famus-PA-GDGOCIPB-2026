package mIO_models

import "net/url"

type Media struct {
	UserId          *string  `json:"user_id"`
	Category        *string  `json:"category"`
	MessageId       *string  `json:"message_id"`
	Extension       *string  `json:"extension"`
	PresignedPutUrl *url.URL `json:"presigned_url"`
	MediaUrl        *url.URL `json:"media_url"`
}

func (m *Media) GenerateKey() string {
	return *m.UserId + "/" + *m.Category + "/" + *m.MessageId + *m.Extension
}
