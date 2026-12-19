package environment

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/meilisearch/meilisearch-go"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	ms_init "Murot-pa/core-api/internal/storage/meilisearch/init"
	mIO_init "Murot-pa/core-api/internal/storage/minio/init"
	mIO_models "Murot-pa/core-api/internal/storage/minio/models"
	pg_init "Murot-pa/core-api/internal/storage/postgres/migrate"
)

type Connection struct {
	PG *gorm.DB
	MO *minio.Client
	MS meilisearch.IndexManager

	// MSHost + MSKey dipakai /health dan init index Meilisearch (REST langsung).
	MSHost string
	MSKey  string
}

// dsnQuote membungkus nilai DSN Postgres (format key=value) dengan petik tunggal
// supaya password/host yang mengandung spasi, petik, atau backslash tidak merusak DSN.
func dsnQuote(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `'`, `\'`)
	return "'" + v + "'"
}

func (d *Deps) ConnectAndInit(ctx context.Context) *Connection {
	if d == nil {
		log.Println("config: Deps nil saat Connect()")
		return &Connection{}
	}

	tz := strings.Trim(strings.TrimSpace(d.PostgresTimezone), `"'`)
	if tz == "" {
		tz = "Asia/Jakarta"
	}
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		dsnQuote(d.PostgresDBDomain),
		dsnQuote(d.PostgresDBUser),
		dsnQuote(d.PostgresDBPass),
		dsnQuote(d.PostgresDBName),
		dsnQuote(d.PostgresDBPort),
		dsnQuote(d.PostgresSSLMode),
		tz,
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

	// Meilisearch butuh URL lengkap (dengan http://), bukan sekadar host:port.
	msScheme := "http"
	msHost := fmt.Sprintf("%s://%s:%s", msScheme, d.MeiliDomain, d.MeiliPort)
	msClient := meilisearch.New(msHost, meilisearch.WithAPIKey(d.MeiliKey))

	// Postgres: migrasi hanya jalan kalau koneksi berhasil (hindari nil pointer panic).
	if pgDB != nil {
		if err := pg_init.Migrate(ctx, pgDB); err != nil {
			log.Printf("config: gagal migrasi Postgres: %v", err)
		}
	} else {
		log.Println("config: migrasi Postgres dilewati (tidak ada koneksi)")
	}

	// MinIO: nama bucket & masa berlaku presigned URL mengikuti .env.
	mIO_models.SetBucketName(d.MinIOMediaBucket)
	mIO_models.SetSignedURLExpire(d.MinIOSignedURLExpireSec)
	if moClient != nil {
		if err := mIO_init.InitBucket(ctx, moClient); err != nil {
			log.Printf("config: gagal init bucket MinIO: %v", err)
		}
	} else {
		log.Println("config: init bucket MinIO dilewati (tidak ada koneksi)")
	}

	// Meilisearch: buat index + atur searchable/filterable/sortable attributes.
	if err := ms_init.EnsureMessageIndex(ctx, msHost, d.MeiliKey); err != nil {
		log.Printf("config: gagal init index Meilisearch: %v", err)
	}
	mim := ms_init.NewIndexManager(ctx, msClient)

	return &Connection{
		PG:     pgDB,
		MO:     moClient,
		MS:     mim,
		MSHost: msHost,
		MSKey:  d.MeiliKey,
	}
}
