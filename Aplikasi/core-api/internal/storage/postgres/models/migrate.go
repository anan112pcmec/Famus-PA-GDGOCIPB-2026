package pg_models

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"gorm.io/gorm"
)

func Migratepg_models(ctx context.Context, db *gorm.DB) error {
	if err := (&ModelRateLimit{}).Migrate(ctx, db); err != nil {
		return err
	}

	if err := (&Users{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&AuthSession{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&UserAICredential{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&BotSession{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&ConsentLog{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&UserConstraintPrompt{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&UserSettings{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&UserPreferredChatType{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&UserPreferredRelationType{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&PrivacyRelationExclusion{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&ChatEntities{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&ScheduledChat{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&Transaction{}).Migrate(ctx, db); err != nil {
		return err
	}
	if err := (&UserModelPreference{}).Migrate(ctx, db); err != nil {
		return err
	}
	return nil
}

func (u *Users) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(u) {
		if err := migrator.CreateTable(u); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", u.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(u); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", u.TableName(), err)
	}
	return nil
}

func (a *AuthSession) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(a) {
		if err := migrator.CreateTable(a); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", a.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(a); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", a.TableName(), err)
	}
	return nil
}

func (u *UserAICredential) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(u) {
		if err := migrator.CreateTable(u); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", u.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(u); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", u.TableName(), err)
	}
	return nil
}

func (b *BotSession) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(b) {
		if err := migrator.CreateTable(b); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", b.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(b); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", b.TableName(), err)
	}
	return nil
}

func (c *ConsentLog) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(c) {
		if err := migrator.CreateTable(c); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", c.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(c); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", c.TableName(), err)
	}
	return nil
}

func (u *UserConstraintPrompt) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(u) {
		if err := migrator.CreateTable(u); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", u.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(u); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", u.TableName(), err)
	}
	return nil
}

func (u *UserSettings) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(u) {
		if err := migrator.CreateTable(u); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", u.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(u); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", u.TableName(), err)
	}
	return nil
}

func (u *UserPreferredChatType) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(u) {
		if err := migrator.CreateTable(u); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", u.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(u); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", u.TableName(), err)
	}
	return nil
}

func (u *UserPreferredRelationType) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(u) {
		if err := migrator.CreateTable(u); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", u.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(u); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", u.TableName(), err)
	}
	return nil
}

func (p *PrivacyRelationExclusion) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(p) {
		if err := migrator.CreateTable(p); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", p.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(p); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", p.TableName(), err)
	}
	return nil
}

func (e *ChatEntities) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(e) {
		if err := migrator.CreateTable(e); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", e.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(e); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", e.TableName(), err)
	}
	return nil
}

func (s *ScheduledChat) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(s) {
		if err := migrator.CreateTable(s); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", s.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(s); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", s.TableName(), err)
	}
	return nil
}

func (t *Transaction) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(t) {
		if err := migrator.CreateTable(t); err != nil {
			return fmt.Errorf("gagal membuat tabel %s: %w", t.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(t); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", t.TableName(), err)
	}
	return nil
}

func (u *UserModelPreference) Migrate(ctx context.Context, db *gorm.DB) error {
	migrator := db.WithContext(ctx).Migrator()
	if !migrator.HasTable(u) {
		if err := migrator.CreateTable(u); err != nil {
			return fmt.Errorf("gagal membuat table %s: %w", u.TableName(), err)
		}
	}
	if err := db.WithContext(ctx).AutoMigrate(u); err != nil {
		return fmt.Errorf("gagal migrasi tabel %s: %w", u.TableName(), err)
	}
	return nil
}

func (m *ModelRateLimit) Migrate(ctx context.Context, db *gorm.DB) error {
	if err := db.WithContext(ctx).AutoMigrate(&ModelRateLimit{}); err != nil {
		return err
	}

	raw, err := os.ReadFile("C:/FAMUS-PA/Aplikasi/core-api/.model_rate_limit.json")
	if err != nil {
		return err
	}

	var records []ModelRateLimit
	if err := json.Unmarshal(raw, &records); err != nil {
		var single ModelRateLimit
		if errSingle := json.Unmarshal(raw, &single); errSingle != nil {
			return err
		}
		records = []ModelRateLimit{single}
	}

	if len(records) == 0 {
		return nil
	}

	return db.WithContext(ctx).Create(&records).Error
}
