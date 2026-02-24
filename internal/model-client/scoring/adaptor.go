package scoring

import (
	"context"
	"math/rand"
	"time"

	"github.com/tarlrsk/rec-service/internal/domain"
	"github.com/tarlrsk/rec-service/lib/errs"
)

type adaptor struct {
	rng *rand.Rand
}

func NewAdaptor() Port {
	return &adaptor{rng: rand.New(rand.NewSource(42))}
}

func (a *adaptor) Execute(ctx context.Context, request Request) ([]Response, error) {
	// 1. Failure Simulation
	if a.rng.Float64() < 0.015 {
		return nil, errs.NewServiceUnavailableError(errs.ErrModelUnavailable, "Recommendation model is temporarily unavailable.")
	}

	// 2. Latency Simulation
	select {
	case <-time.After(time.Duration(30+a.rng.Intn(21)) * time.Millisecond):
		// Continue
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	results := make([]Response, len(request.Contents))
	for i, c := range request.Contents {
		results[i] = Response{
			Content: c,
			Score:   a.calculateHeuristicScore(c, request.GenrePreference),
		}
	}

	return results, nil
}

func (a *adaptor) calculateHeuristicScore(content domain.Content, genrePreference map[string]float64) float64 {
	popularityComponent := content.PopularityScore * 0.4

	genrePrefScore, exists := genrePreference[content.Genre]
	if !exists {
		genrePrefScore = 0.1
	}
	genreBoost := genrePrefScore * 0.35

	daysSinceCreation := time.Since(content.CreatedAt).Hours() / 24
	recencyFactor := 1.0 / (1.0 + daysSinceCreation/365.0) //
	recencyComponent := recencyFactor * 0.15

	randomNoise := (a.rng.Float64()*0.1 - 0.05) * 0.1

	return popularityComponent + genreBoost + recencyComponent + randomNoise
}
