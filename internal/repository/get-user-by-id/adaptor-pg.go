package getuserbyid

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tarlrsk/rec-service/internal/domain"
	"github.com/tarlrsk/rec-service/lib/errs"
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
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, errs.NewNotFoundError(errs.ErrUserNotFound, fmt.Sprintf("User with ID %v does not exist", request.UserId))
	case err != nil:
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return &user, nil
}
