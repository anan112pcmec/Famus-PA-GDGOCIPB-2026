package mIO_models

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"

	models_enums "Murot-pa/core-api/internal/enums"
)

// Put menyimpan file. key = path objek, mis. "<user_id>/<chat_id>/<message_id>.jpg"
// (konvensi key final ikut skema data; ini baru kerangka). size = -1 kalau tidak diketahui.
func (m *Media) Put(ctx context.Context, mc *minio.Client) int {
	if m.UserId == nil || m.Category == nil || models_enums.MediaCategoryCheck(*m.Category) || m.MessageId == nil || m.Extension == nil || IsAllowedMedia(*m.Extension) {
		return http.StatusBadRequest
	}

	u, err := mc.PresignedPutObject(ctx, BucketName(), m.GenerateKey(), time.Minute*2)
	if err != nil {
		return http.StatusInternalServerError
	}
	m.PresignedPutUrl = u
	return http.StatusOK
}

// Get mengambil file sebagai stream. Caller wajib Close().
func (m *Media) Get(ctx context.Context, mc *minio.Client) int {
	if m.UserId == nil || m.Category == nil || models_enums.MediaCategoryCheck(*m.Category) || m.MessageId == nil || m.Extension == nil || IsAllowedMedia(*m.Extension) {
		return http.StatusBadRequest
	}

	u, err := mc.PresignedGetObject(ctx, BucketName(), m.GenerateKey(), time.Hour*2, url.Values{})
	if err != nil {
		return http.StatusNotFound
	}

	m.MediaUrl = u
	return http.StatusOK
}

// Remove menghapus file (mis. saat user mencabut izin / menghapus data).
func (m *Media) Remove(ctx context.Context, mc *minio.Client) int {
	if m.UserId == nil || m.Category == nil || models_enums.MediaCategoryCheck(*m.Category) || m.MessageId == nil || m.Extension == nil || IsAllowedMedia(*m.Extension) {
		return http.StatusBadRequest
	}

	if err := mc.RemoveObject(ctx, BucketName(), m.GenerateKey(), minio.RemoveObjectOptions{}); err != nil {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}
