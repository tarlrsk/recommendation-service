package scoring

import (
	"context"

	"github.com/tarlrsk/rec-service/internal/domain"
)

type Port interface {
	Execute(ctx context.Context, request Request) ([]Response, error)
}

type Request struct {
	Contents        []domain.Content
	GenrePreference map[string]float64
}

type Response = domain.ScoredContent
