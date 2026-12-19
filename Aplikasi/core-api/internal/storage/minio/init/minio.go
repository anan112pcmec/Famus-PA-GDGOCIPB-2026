package mIO_init

import (
	"errors"

	mIO_models "Murot-pa/core-api/internal/storage/minio/models"
	"context"

	"github.com/minio/minio-go/v7"
)

func InitBucket(ctx context.Context, mc *minio.Client) error {
	if mc == nil {
		return errors.New("client MinIO belum tersedia")
	}

	exist, err := mc.BucketExists(ctx, mIO_models.BucketName())
	if err != nil {
		return err
	}

	if exist {
		return nil
	}
	return mc.MakeBucket(ctx, mIO_models.BucketName(), minio.MakeBucketOptions{})
}

// Ping dipakai /health.
func Ping(ctx context.Context, mc *minio.Client) error {
	if mc == nil {
		return errors.New("client MinIO belum tersedia")
	}
	_, err := mc.BucketExists(ctx, mIO_models.BucketName())
	return err
}
