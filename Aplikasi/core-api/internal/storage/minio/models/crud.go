package mIO_models

import (
	"context"
	"net/http"
	"net/url"

	"github.com/minio/minio-go/v7"
)

// Put membuat presigned URL untuk upload file.
// Key objek: <user_id>/<category>/<message_id><.ext> (lihat GenerateKey).
func (m *Media) Put(ctx context.Context, mc *minio.Client) int {
	if !m.Valid() {
		return http.StatusBadRequest
	}
	if mc == nil {
		return http.StatusServiceUnavailable
	}

	u, err := mc.PresignedPutObject(ctx, BucketName(), m.GenerateKey(), signedURLExpire)
	if err != nil {
		return http.StatusInternalServerError
	}
	url := u.String()
	m.PresignedPutUrl = &url
	return http.StatusOK
}

// Get membuat presigned URL untuk download/melihat file.
func (m *Media) Get(ctx context.Context, mc *minio.Client) int {
	if !m.Valid() {
		return http.StatusBadRequest
	}
	if mc == nil {
		return http.StatusServiceUnavailable
	}

	u, err := mc.PresignedGetObject(ctx, BucketName(), m.GenerateKey(), signedURLExpire, url.Values{})
	if err != nil {
		return http.StatusNotFound
	}

	url := u.String()
	m.MediaUrl = &url
	return http.StatusOK
}

// Remove menghapus file (mis. saat user mencabut izin / menghapus data).
func (m *Media) Remove(ctx context.Context, mc *minio.Client) int {
	if !m.Valid() {
		return http.StatusBadRequest
	}
	if mc == nil {
		return http.StatusServiceUnavailable
	}

	if err := mc.RemoveObject(ctx, BucketName(), m.GenerateKey(), minio.RemoveObjectOptions{}); err != nil {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}
