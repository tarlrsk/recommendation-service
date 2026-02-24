package getrecommendationscontentbyuserid

import (
	"context"
	"fmt"
	"time"

	"github.com/tarlrsk/rec-service/internal/model-client/scoring"
	getallcontents "github.com/tarlrsk/rec-service/internal/repository/get-all-contents"
	getuserbyid "github.com/tarlrsk/rec-service/internal/repository/get-user-by-id"
	getuserwatchhistorycontentbyuserid "github.com/tarlrsk/rec-service/internal/repository/get-user-watch-history-content-by-user-id"
	"github.com/tarlrsk/rec-service/internal/repository/redis"
)

type service struct {
	redisRepo   redis.Port
	getUserRepo getuserbyid.Port
	historyRepo getuserwatchhistorycontentbyuserid.Port
	contentRepo getallcontents.Port
	scorer      scoring.Port
}

func New(
	redisRepo redis.Port,
	getUserRepo getuserbyid.Port,
	historyRepo getuserwatchhistorycontentbyuserid.Port,
	contentRepo getallcontents.Port,
	scorer scoring.Port,
) Service {
	return &service{
		redisRepo:   redisRepo,
		getUserRepo: getUserRepo,
		historyRepo: historyRepo,
		contentRepo: contentRepo,
		scorer:      scorer,
	}
}

func (s *service) Execute(request Request, ctx context.Context) (*Response, error) {
	_, err := s.getUserRepo.Execute(ctx, getuserbyid.Request{UserId: request.UserId})
	if err != nil {
		return nil, err
	}

	cacheKey := fmt.Sprintf("rec:user:%d:limit:%d", request.UserId, request.Limit)
	var cachedData []RecommendedContent
	found, _ := s.redisRepo.GetCache(ctx, cacheKey, &cachedData)
	if found {
		return &Response{
			UserId:              request.UserId,
			RecommendedContents: cachedData,
			MetaData: MetaData{
				CacheHit:    true,
				GeneratedAt: time.Now().Format(time.RFC3339),
				TotalCount:  len(cachedData),
			},
		}, nil
	}

	history, err := s.historyRepo.Execute(ctx, getuserwatchhistorycontentbyuserid.Request{UserId: request.UserId})
	if err != nil {
		return nil, err
	}

	genrePrefs := s.calculateGenrePreferences(history)

	watchedIDs := make([]int64, len(history))
	for i, h := range history {
		watchedIDs[i] = h.ContentId
	}

	candidates, err := s.contentRepo.Execute(ctx, getallcontents.Request{
		ExcludeContentIds: watchedIDs,
		Limit:             request.Limit,
	})
	if err != nil {
		return nil, err
	}

	scoredItems, err := s.scorer.Execute(ctx, scoring.Request{
		Contents:        candidates,
		GenrePreference: genrePrefs,
	})

	if err != nil {
		return nil, err
	}

	var finalResults []RecommendedContent
	finalResults = s.rankByModelScore(scoredItems, request.Limit)

	_ = s.redisRepo.SetCache(ctx, cacheKey, finalResults, 10*time.Minute)

	return &Response{
		UserId:              request.UserId,
		RecommendedContents: finalResults,
		MetaData: MetaData{
			CacheHit:    false,
			GeneratedAt: time.Now().Format(time.RFC3339),
			TotalCount:  len(finalResults),
		},
	}, nil

}
