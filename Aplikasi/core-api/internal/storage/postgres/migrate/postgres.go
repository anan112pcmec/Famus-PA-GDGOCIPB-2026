// Package storage = koneksi ke Postgres (auth & pengaturan) dan Meilisearch (chat & analitik).
package pg_init

import (
	"context"

	"gorm.io/gorm"

	models_enums "Murot-pa/core-api/internal/enums"
	pg_models "Murot-pa/core-api/internal/storage/postgres/models"
)

// Migrate membuat/menyesuaikan 13 tabel sesuai internal/pg_models. Panggil sekali saat startup.
func Migrate(ctx context.Context, db *gorm.DB) error {
	// email memakai tipe citext (tidak peka huruf besar/kecil)
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS citext").Error; err != nil {
		return err
	}

	if err := models_enums.MigrateEnums(ctx, db); err != nil {
		return err
	}

	if err := pg_models.Migratepg_models(ctx, db); err != nil {
		return err
	}

	return nil
}
