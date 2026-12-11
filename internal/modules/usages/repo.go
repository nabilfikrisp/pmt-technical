package usages

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pmt-technical/internal/db"
	"pmt-technical/internal/modules/subscribers"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, record Usage) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO usages (subscriber_id, call_minutes, sms_count, data_usage_mb, "timestamp")
		VALUES ($1, $2, $3, $4, $5)`,
		record.SubscriberID, record.CallMinutes, record.SMSCount, record.DataUsageMB, record.Timestamp)
	if db.IsForeignKeyViolation(err, "usages_subscriber_id_fkey") {
		return subscribers.ErrSubscriberNotFound
	}
	if err != nil {
		return fmt.Errorf("usages - PostgresRepository.Create - insert usage: %w", err)
	}
	return nil
}

func (r *PostgresRepository) List(ctx context.Context, subscriberID string, offset, limit int) ([]Usage, int, error) {
	from := "FROM usages"
	args := pgx.NamedArgs{}
	if subscriberID != "" {
		from += " WHERE subscriber_id = @subscriber_id"
		args["subscriber_id"] = subscriberID
	}

	var records []Usage
	var total int
	options := pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}
	err := pgx.BeginTxFunc(ctx, r.pool, options, func(tx pgx.Tx) error {
		countSQL := "SELECT count(*) " + from
		if err := tx.QueryRow(ctx, countSQL, args).Scan(&total); err != nil {
			return err
		}

		args["limit"] = limit
		args["offset"] = offset

		pageSQL := `
			SELECT subscriber_id, call_minutes, sms_count, data_usage_mb, "timestamp"
			` + from + `
			ORDER BY id
			LIMIT @limit OFFSET @offset`
		rows, err := tx.Query(ctx, pageSQL, args)
		if err != nil {
			return err
		}
		records, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Usage])
		return err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("usages - PostgresRepository.List - list usages: %w", err)
	}
	return records, total, nil
}
