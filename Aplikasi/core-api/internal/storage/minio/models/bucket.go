package mIO_models

import "time"

// Default sama dengan perilaku sebelumnya; dioverride dari .env saat startup
// lewat SetBucketName / SetSignedURLExpire (dipanggil di environment.ConnectAndInit).
var (
	bucketName      = "users"
	signedURLExpire = 500 * time.Second
)

func BucketName() string {
	return bucketName
}

// SetBucketName mengganti nama bucket (MINIO_MEDIA_BUCKET). Nilai kosong diabaikan.
func SetBucketName(name string) {
	if name != "" {
		bucketName = name
	}
}

// SetSignedURLExpire mengatur masa berlaku presigned URL (MINIO_SIGNED_URL_EXPIRE_SEC). Nilai <= 0 diabaikan.
func SetSignedURLExpire(sec int) {
	if sec > 0 {
		signedURLExpire = time.Duration(sec) * time.Second
	}
}
