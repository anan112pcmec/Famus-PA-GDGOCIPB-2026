package environment

import (
	"context"
	"fmt"
	"log"

	"github.com/meilisearch/meilisearch-go"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	ms_init "Murot-pa/core-api/internal/storage/meilisearch/init"
	mIO_init "Murot-pa/core-api/internal/storage/minio/init"
	pg_init "Murot-pa/core-api/internal/storage/postgres/migrate"
)

type Connection struct {
	PG *gorm.DB
	MO *minio.Client
	MS meilisearch.IndexManager
}

func (d *Deps) ConnectAndInit(ctx context.Context) *Connection {
	if d == nil {
		log.Println("config: Deps nil saat Connect()")
		return &Connection{}
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		d.PostgresDBDomain,
		d.PostgresDBUser,
		d.PostgresDBPass,
		d.PostgresDBName,
		d.PostgresDBPort,
		d.PostgresSSLMode,
		d.PostgresTimezone,
	)
	pgDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Printf("config: gagal konek Postgres: %v", err)
		pgDB = nil
	}

	moEndpoint := fmt.Sprintf("%s:%s", d.MinIODomain, d.MinIOPort)
	moClient, err := minio.New(moEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(d.MinIOAccessKey, d.MinIOSecretKey, ""),
		Secure: d.MinIOUseSSL,
	})
	if err != nil {
		log.Printf("config: gagal konek MinIO: %v", err)
		moClient = nil
	}

	msHost := fmt.Sprintf("http://%s:%s", d.MeiliDomain, d.MeiliPort)
	msClient := meilisearch.New(msHost, meilisearch.WithAPIKey(d.MeiliKey))

	if err := pg_init.Migrate(ctx, pgDB); err != nil {
		fmt.Print("Gagal: ", err)
	}

	if err := mIO_init.InitBucket(ctx, moClient); err != nil {
		fmt.Print("Gagal: ", err)
	}

	mim := ms_init.NewIndexManager(ctx, msClient)

	return &Connection{
		PG: pgDB,
		MO: moClient,
		MS: mim,
	}
}
