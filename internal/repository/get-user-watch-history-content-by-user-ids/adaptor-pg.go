package getuserwatchhistorycontentbyuserids

import (
	"context"
	"fmt"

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

func (a *adaptor) Execute(ctx context.Context, request Request) (map[int64][]domain.UserWatchHistoryJoinContent, error) {
	rows, err := a.db.Query(
		ctx,
		`SELECT 
            uwh.user_id,
            uwh.id as watch_history_id,
            uwh.watched_at,
            c.id as content_id,
            c.title,
            c.genre,
            c.popularity_score
        FROM user_watch_history uwh
        JOIN content c ON c.id = uwh.content_id
        WHERE uwh.user_id = ANY($1)
        ORDER BY uwh.watched_at DESC`,
		request.UserIds,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query batch watch history: %w", err)
	}
	defer rows.Close()

	resultMap := make(map[int64][]domain.UserWatchHistoryJoinContent)

	for rows.Next() {
		var userId int64
		var h domain.UserWatchHistoryJoinContent

		err := rows.Scan(
			&userId,
			&h.WatchHistoryId,
			&h.WatchedAt,
			&h.ContentId,
			&h.Title,
			&h.Genre,
			&h.PopularityScore,
		)
		if err != nil {
			return nil, err
		}

		resultMap[userId] = append(resultMap[userId], h)
	}

	return resultMap, nil
}
