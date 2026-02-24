package domain

import "time"

type Content struct {
	Id              int64     `db:"id"`
	Title           string    `db:"title"`
	Genre           string    `db:"genre"`
	PopularityScore float64   `db:"popularity_score"`
	CreatedAt       time.Time `db:"created_at"`
}
