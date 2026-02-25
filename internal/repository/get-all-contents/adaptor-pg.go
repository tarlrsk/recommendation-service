package getallcontents

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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

func (a *adaptor) Execute(ctx context.Context, request Request) ([]Response, error) {
	query := `SELECT id, title, genre, popularity_score, created_at
		FROM content`

	args := []interface{}{}
	argCount := 1

	if len(request.ExcludeContentIds) > 0 {
		query += fmt.Sprintf(" WHERE id != ALL($%d)", argCount)
		args = append(args, request.ExcludeContentIds)
		argCount++
	}

	query += " ORDER BY popularity_score DESC"

	limit := request.Limit
	if limit <= 0 {
		limit = 100
	}

	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, limit)

	rows, err := a.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query candidate contents: %w", err)
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[Response])
}
