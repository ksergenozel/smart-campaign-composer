package storage

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var schema string

//go:embed migrations/002_delivery_reliability.sql
var deliveryReliability string

//go:embed migrations/003_audience.sql
var audience string

//go:embed migrations/004_personalization.sql
var personalization string

//go:embed migrations/005_scheduled_send.sql
var scheduledSend string

//go:embed migrations/006_recipient_language.sql
var recipientLanguage string

//go:embed migrations/007_language_approval.sql
var languageApproval string

//go:embed migrations/008_delivery_variant.sql
var deliveryVariant string

//go:embed migrations/009_campaign_workspace.sql
var campaignWorkspace string

//go:embed migrations/010_demo_audiences.sql
var demoAudiences string

//go:embed migrations/011_deleted_campaigns.sql
var deletedCampaigns string

//go:embed migrations/012_unique_seed_phones.sql
var uniqueSeedPhones string

//go:embed migrations/013_delivery_channel_cooldowns.sql
var deliveryChannelCooldowns string

//go:embed migrations/014_mock_acceptances.sql
var mockAcceptances string

//go:embed migrations/015_preview_channel_counts.sql
var previewChannelCounts string

//go:embed migrations/016_campaign_created_at.sql
var campaignCreatedAt string

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	if dsn == "" {
		return nil, errors.New("database URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version integer PRIMARY KEY)`); err != nil {
		return err
	}
	for i, migration := range []string{deliveryReliability, audience, personalization, scheduledSend, recipientLanguage, languageApproval, deliveryVariant, campaignWorkspace, demoAudiences, deletedCampaigns, uniqueSeedPhones, deliveryChannelCooldowns, mockAcceptances, previewChannelCounts, campaignCreatedAt} {
		var version int
		err := tx.QueryRowContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING RETURNING version`, i+2).Scan(&version)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, migration); err != nil {
			return err
		}
	}
	return tx.Commit()
}
