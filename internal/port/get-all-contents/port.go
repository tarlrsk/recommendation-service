package getallcontents

import (
	"context"

	"github.com/tarlrsk/rec-service/internal/domain"
)

type Port interface {
	Execute(request Request, ctx context.Context) ([]Response, error)
}

type Request struct {
	ExcludeContentIds []int64
	Limit             int
}

type Response = domain.Content
