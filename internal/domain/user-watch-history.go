package domain

import "time"

type UserWatchHistory struct {
	Id        int64     `db:"id"`
	UserId    int64     `db:"user_id"`
	ContentId int64     `db:"content_id"`
	WatchedAt time.Time `db:"watched_at"`
}
