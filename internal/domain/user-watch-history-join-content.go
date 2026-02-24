package domain

import "time"

type UserWatchHistoryJoinContent struct {
	Id              int64     `db:"watch_history_id"`
	WatchedAt       time.Time `db:"watched_at"`
	ContentId       int64     `db:"content_id"`
	Title           string    `db:"title"`
	Genre           string    `db:"genre"`
	PopularityScore float64   `db:"popularity_score"`
}
