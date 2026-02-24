package getuserbyid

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

func (a *adaptor) Execute(request Request, ctx context.Context) (*Response, error) {
	var user domain.User
	err := a.db.QueryRow(
		ctx,
		`SELECT id, age, country, subscription_type, created_at
		FROM users
		WHERE id = $1`,
		request.UserId,
	).Scan(
		&user.Id,
		&user.Age,
		&user.Country,
		&user.SubscriptionType,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return &user, nil
}
