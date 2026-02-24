package getrecommendationscontentbyuserid

import "context"

type Service interface {
	Execute(request Request, context context.Context) (*Response, error)
}

type Request struct {
	UserId int64 `uri:"user_id" binding:"required"`
	Limit  int   `form:"limit" binding:"min=0,max=50"`
}

type Response struct {
	UserId              int64                `json:"user_id"`
	RecommendedContents []RecommendedContent `json:"recommended_contents"`
	MetaData            MetaData             `json:"meta_data"`
}

type RecommendedContent struct {
	ContentId       int64   `json:"content_id"`
	Title           string  `json:"title"`
	Genre           string  `json:"genre"`
	PopularityScore float64 `json:"popularity_score"`
	Score           float64 `json:"score"`
}

type MetaData struct {
	CacheHit    bool   `json:"cache_hit"`
	GeneratedAt string `json:"generated_at"`
	TotalCount  int    `json:"total_count"`
}
