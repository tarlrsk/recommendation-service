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

func (a *adaptor) Execute(request Request, ctx context.Context) ([]Response, error) {
	query := `SELECT id, title, genre, popularity_score, created_at
        FROM content
        WHERE id != ALL($1)
        ORDER BY popularity_score DESC
        LIMIT $2`

	limit := request.Limit
	if limit <= 0 {
		limit = 100
	}

	rows, err := a.db.Query(ctx, query, request.ExcludeContentIds, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query candidate contents: %w", err)
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[Response])
}
