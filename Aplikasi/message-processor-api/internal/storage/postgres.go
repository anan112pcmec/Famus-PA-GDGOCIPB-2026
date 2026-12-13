// Package storage = koneksi ke Postgres (auth & pengaturan) dan Meilisearch (chat & analitik).
package storage

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// OpenPostgres membuka koneksi GORM.
// TODO: tambahkan model + AutoMigrate/migrasi setelah skema database jadi.
func OpenPostgres(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
