package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ulugbek0217/kinobot/internal/database/sqlc"
)

type Store interface {
	sqlc.Querier
	ExecTx(ctx context.Context, fn func(sqlc.Querier) error) error
}

type sqlStore struct {
	db *pgxpool.Pool
	*sqlc.Queries
}

func NewStore(db *pgxpool.Pool) Store {
	return &sqlStore{
		db:      db,
		Queries: sqlc.New(db),
	}
}

func (s *sqlStore) ExecTx(ctx context.Context, fn func(sqlc.Querier) error) error {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("tranzaksiyani boshlashda xato: %w", err)
	}

	q := sqlc.New(tx) // Tranzaksiya ichida yangi querier
	err = fn(q)
	if err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("tx err: %v, rollback err: %v", err, rbErr)
		}
		return err
	}

	return tx.Commit(ctx)
}
