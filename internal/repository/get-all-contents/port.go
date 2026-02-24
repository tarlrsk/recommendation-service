package getallcontents

import (
	"context"

	"github.com/tarlrsk/rec-service/internal/domain"
)

type Port interface {
	Execute(ctx context.Context, request Request) ([]Response, error)
}

type Request struct {
	ExcludeContentIds []int64
	Limit             int
}

type Response = domain.Content
