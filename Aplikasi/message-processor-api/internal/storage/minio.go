package storage

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// AllowedMediaExt = jenis file media yang boleh ditangkap (sesuai rancangan, juga harus diizinkan user di Pengaturan).
var AllowedMediaExt = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".pdf": true,
	".ogg": true, ".opus": true, ".mp3": true, ".m4a": true, ".mp4": true,
}

// IsAllowedMedia memeriksa ekstensi nama file terhadap daftar di atas.
func IsAllowedMedia(filename string) bool {
	return AllowedMediaExt[strings.ToLower(filepath.Ext(filename))]
}

// MediaStore membungkus client MinIO untuk satu bucket media.
// minio-go berbicara S3, jadi MinIO bisa diganti storage S3-compatible lain tanpa ubah kode pemanggil.
type MediaStore struct {
	client *minio.Client
	bucket string
}

func NewMediaStore(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*MediaStore, error) {
	c, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("init minio: %w", err)
	}
	return &MediaStore{client: c, bucket: bucket}, nil
}

// EnsureBucket membuat bucket kalau belum ada. Panggil sekali saat startup.
func (m *MediaStore) EnsureBucket(ctx context.Context) error {
	exists, err := m.client.BucketExists(ctx, m.bucket)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	return m.client.MakeBucket(ctx, m.bucket, minio.MakeBucketOptions{})
}

// Ping dipakai /health.
func (m *MediaStore) Ping(ctx context.Context) error {
	_, err := m.client.BucketExists(ctx, m.bucket)
	return err
}

// Put menyimpan file. key = path objek, mis. "<user_id>/<chat_id>/<message_id>.jpg"
// (konvensi key final ikut skema data; ini baru kerangka). size = -1 kalau tidak diketahui.
func (m *MediaStore) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	_, err := m.client.PutObject(ctx, m.bucket, key, r, size, minio.PutObjectOptions{ContentType: contentType})
	return err
}

// Get mengambil file sebagai stream. Caller wajib Close().
func (m *MediaStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	return m.client.GetObject(ctx, m.bucket, key, minio.GetObjectOptions{})
}

// PresignedURL membuat URL sementara agar dashboard bisa menampilkan/mengunduh media langsung.
func (m *MediaStore) PresignedURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	u, err := m.client.PresignedGetObject(ctx, m.bucket, key, expiry, nil)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// Remove menghapus file (mis. saat user mencabut izin / menghapus data).
func (m *MediaStore) Remove(ctx context.Context, key string) error {
	return m.client.RemoveObject(ctx, m.bucket, key, minio.RemoveObjectOptions{})
}
