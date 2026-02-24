package getuserwatchhistorycontentbyuserid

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
	rows, err := a.db.Query(
		ctx,
		`SELECT
			uwh.id as watch_history_id,
			uwh.watched_at,
			c.id as content_id,
			c.title,
			c.genre,
			c.popularity_score
		FROM user_watch_history uwh
		JOIN content c ON c.id = uwh.content_id
		WHERE uwh.user_id = $1
		ORDER BY uwh.watched_at DESC`,
		request.UserId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query user watch history content: %w", err)
	}

	return pgx.CollectRows(rows, pgx.RowToStructByName[Response])
}
