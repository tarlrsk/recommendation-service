package searchusers

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tarlrsk/rec-service/internal/domain"
)

type adaptor struct {
	db *pgxpool.Pool
}

func NewAdaptorPG(
	db *pgxpool.Pool,
) Port {
	return &adaptor{
		db: db,
	}
}

func (a *adaptor) Execute(ctx context.Context, request Request) (*Response, error) {
	offset := (request.Page - 1) * request.Limit

	var total int
	err := a.db.QueryRow(ctx, "SELECT COUNT(id) FROM users").Scan(&total)
	if err != nil {
		return nil, err
	}

	query := `SELECT id, age, country, subscription_type, created_at
		FROM users
		ORDER BY id ASC
		LIMIT $1
		OFFSET $2`
	rows, err := a.db.Query(ctx, query, request.Limit, offset)
	if err != nil {
		return nil, err
	}

	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.User])
	if err != nil {
		return nil, err
	}

	return &Response{
		TotalUsers: int64(total),
		Users:      users,
	}, nil
}
