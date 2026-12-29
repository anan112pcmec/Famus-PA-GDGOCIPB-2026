package models_enums

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

func MigrateEnums(ctx context.Context, db *gorm.DB) error {
	if err := migrateRelationLabel(ctx, db); err != nil {
		return err
	}
	if err := migrateChatType(ctx, db); err != nil {
		return err
	}
	if err := migrateChatKind(ctx, db); err != nil {
		return err
	}
	if err := migrateBotSessionStatus(ctx, db); err != nil {
		return err
	}
	if err := migrateTransactionType(ctx, db); err != nil {
		return err
	}
	if err := migrateThreatLevel(ctx, db); err != nil {
		return err
	}
	if err := migrateEntity(ctx, db); err != nil {
		return err
	}
	if err := migrateNamaHari(ctx, db); err != nil {
		return err
	}
	if err := migrateUrgencyLevel(ctx, db); err != nil {
		return err
	}
	if err := migrateMediaCategory(ctx, db); err != nil {
		return err
	}
	if err := migrateMonitoringType(ctx, db); err != nil {
		return err
	}
	if err := migrateModel(ctx, db); err != nil {
		return err
	}
	if err := migrateTierKey(ctx, db); err != nil {
		return err
	}
	return nil
}

func migrateEnumType(ctx context.Context, db *gorm.DB, typeName string, values []string) error {
	quotedValues := make([]string, len(values))
	for i, v := range values {
		escaped := strings.ReplaceAll(v, "'", "''")
		quotedValues[i] = fmt.Sprintf("'%s'", escaped)
	}

	query := fmt.Sprintf(`
		DO $$
		BEGIN
			CREATE TYPE %s AS ENUM (%s);
		EXCEPTION
			WHEN duplicate_object THEN null;
		END
		$$;
	`, typeName, strings.Join(quotedValues, ", "))

	if err := db.WithContext(ctx).Exec(query).Error; err != nil {
		return fmt.Errorf("gagal membuat enum %s: %w", typeName, err)
	}

	return nil
}

func migrateRelationLabel(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, RelationLabelName(), []string{
		RelationFriend,
		RelationFamily,
		RelationPartner,
		RelationWorkPartner,
		RelationProductive,
		RelationTransactional,
		RelationUnknown,
	})
}

func migrateChatType(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, ChatTypeName(), []string{
		ChatCurhat,
		ChatBiasa,
		ChatPekerjaan,
		ChatProductive,
		ChatTransaksional,
		ChatAncaman,
		ChatSpam,
	})
}

func migrateChatKind(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, ChatKindName(), []string{
		KindContact,
		KindGroup,
		KindCommunity,
	})
}

func migrateBotSessionStatus(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, BotSessionStatusName(), []string{
		BotPairing,
		BotPaired,
		BotCanceled,
		BotUnpaired,
	})
}

func migrateTransactionType(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, TransactionTypeName(), []string{
		Expense,
		Income,
	})
}

func migrateThreatLevel(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, ThreatLevelName(), []string{
		ThreatLow,
		ThreatMedium,
		ThreatHigh,
	})
}

func migrateEntity(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, EntityName(), []string{
		Pengguna,
		AIAgent,
	})
}

func migrateNamaHari(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, NamaHariName(), []string{
		Senin,
		Selasa,
		Rabu,
		Kamis,
		Jumat,
		Sabtu,
		Minggu,
	})
}

func migrateUrgencyLevel(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, UrgencyLevelName(), []string{
		Urgent,
		Penting,
		BiasaSaja,
		TidakPenting,
	})
}

func migrateMediaCategory(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, MediaCategoryName(), []string{
		Image,
		Document,
		Audio,
		Video,
	})
}

func migrateMonitoringType(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, MonitoringTypeName(), []string{
		SafeWellMonitoring,
		UnsafeRealtimeMonitoring,
	})
}

func migrateModel(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, ModelName(), []string{
		Gemma327B,
		GeminiTPFFlashLite,
		GeminiTPEFlash,
		GeminiHelium,
		Gemma426BA4B,
		Gemma431B,
		Gemma4E2B,
		Gemma4E4B,
		Gemma412B,
	})
}

func migrateTierKey(ctx context.Context, db *gorm.DB) error {
	return migrateEnumType(ctx, db, TierKeyName(), []string{
		Free,
		One,
		Two,
		Three,
	})
}
