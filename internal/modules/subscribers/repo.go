package subscribers

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (Subscriber, error) {
	var record Subscriber
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, plan, activation_date
		FROM subscribers
		WHERE id = $1`, id).Scan(&record.ID, &record.Name, &record.Plan, &record.ActivationDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return Subscriber{}, ErrSubscriberNotFound
	}
	if err != nil {
		return Subscriber{}, fmt.Errorf("subscribers - PostgresRepository.GetByID - read subscriber: %w", err)
	}
	return record, nil
}

func (r *PostgresRepository) GetAll(ctx context.Context, offset, limit int) ([]Subscriber, int, error) {
	var records []Subscriber
	var total int
	options := pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}
	err := pgx.BeginTxFunc(ctx, r.pool, options, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM subscribers`).Scan(&total); err != nil {
			return err
		}

		rows, err := tx.Query(ctx, `
			SELECT id, name, plan, activation_date
			FROM subscribers
			ORDER BY id
			LIMIT $1 OFFSET $2`, limit, offset)
		if err != nil {
			return err
		}
		records, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Subscriber])
		return err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("subscribers - PostgresRepository.GetAll - list subscribers: %w", err)
	}
	return records, total, nil
}
