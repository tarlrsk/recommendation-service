package domain

import "time"

type User struct {
	Id               int64     `db:"id"`
	Age              int       `db:"age"`
	Country          string    `db:"country"`
	SubscriptionType string    `db:"subscription_type"`
	CreatedAt        time.Time `db:"created_at"`
}
