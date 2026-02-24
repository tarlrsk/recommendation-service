package getrecommendcontentbyuserid

import (
	"context"

	"github.com/tarlrsk/rec-service/internal/model-client/scoring"
	getallcontents "github.com/tarlrsk/rec-service/internal/repository/get-all-contents"
	getuserwatchhistorycontentbyuserid "github.com/tarlrsk/rec-service/internal/repository/get-user-watch-history-content-by-user-id"
)

type service struct {
	historyRepo getuserwatchhistorycontentbyuserid.Port
	contentRepo getallcontents.Port
	scorer      scoring.Port
}

func New(
	historyRepo getuserwatchhistorycontentbyuserid.Port,
	contentRepo getallcontents.Port,
	scorer scoring.Port,
) Service {
	return &service{
		historyRepo: historyRepo,
		contentRepo: contentRepo,
		scorer:      scorer,
	}
}

func (s *service) Execute(request Request, ctx context.Context) (*Response, error) {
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
		Limit:             100,
	})
	if err != nil {
		return nil, err
	}

	scoredItems, err := s.scorer.Execute(ctx, scoring.Request{
		Contents:        candidates,
		GenrePreference: genrePrefs,
	})

	var finalResults []RecommendedContent
	if err != nil {
		finalResults = s.rankByPopularity(candidates, request.Limit)
	} else {
		finalResults = s.rankByModelScore(scoredItems, request.Limit)
	}

	return &Response{
		UserId:              request.UserId,
		RecommendedContents: finalResults,
	}, nil

}
