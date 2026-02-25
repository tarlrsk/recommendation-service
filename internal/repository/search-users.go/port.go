package searchusers

import (
	"context"

	"github.com/tarlrsk/rec-service/internal/domain"
)

type Port interface {
	Execute(ctx context.Context, request Request) (*Response, error)
}

type Request struct {
	Page  int
	Limit int
}

type Response struct {
	TotalUsers int64
	Users      []domain.User
}
