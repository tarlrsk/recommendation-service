package getrecommendationsbatch

import (
	"context"
)

const defaultContentLimit = 10
const defaultContentBatchSize = 500

type Service interface {
	Execute(ctx context.Context, request Request) (*Response, error)
}

type Request struct {
	Page  int `form:"page" binding:"min=1"`
	Limit int `form:"limit" binding:"min=1,max=100"`
}

type Response struct {
	Page       int                  `json:"page"`
	Limit      int                  `json:"limit"`
	TotalUsers int64                `json:"total_users"`
	Results    []UserRecommendation `json:"results"`
	Summary    Summary              `json:"summary"`
	Metadata   Metadata             `json:"metadata"`
}

type UserRecommendation struct {
	UserId          int64                `json:"user_id"`
	Recommendations []RecommendedContent `json:"recommendations,omitempty"`
	Status          string               `json:"status"`
	ErrorCode       string               `json:"error,omitempty"`
	ErrorMessage    string               `json:"message,omitempty"`
}

type RecommendedContent struct {
	ContentId       int64   `json:"content_id"`
	Title           string  `json:"title"`
	Genre           string  `json:"genre"`
	PopularityScore float64 `json:"popularity_score"`
	Score           float64 `json:"score"`
}

type Summary struct {
	SuccessCount     int `json:"success_count"`
	FailedCount      int `json:"failed_count"`
	ProcessingTimeMs int `json:"processing_time_ms"`
}

type Metadata struct {
	GeneratedAt string `json:"generated_at"`
}
