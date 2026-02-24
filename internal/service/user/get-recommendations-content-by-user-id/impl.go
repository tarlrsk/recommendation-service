package getrecommendationscontentbyuserid

import (
	"context"

	"github.com/tarlrsk/rec-service/internal/model-client/scoring"
	getallcontents "github.com/tarlrsk/rec-service/internal/repository/get-all-contents"
	getuserbyid "github.com/tarlrsk/rec-service/internal/repository/get-user-by-id"
	getuserwatchhistorycontentbyuserid "github.com/tarlrsk/rec-service/internal/repository/get-user-watch-history-content-by-user-id"
)

type service struct {
	getUserRepo getuserbyid.Port
	historyRepo getuserwatchhistorycontentbyuserid.Port
	contentRepo getallcontents.Port
	scorer      scoring.Port
}

func New(
	getUserRepo getuserbyid.Port,
	historyRepo getuserwatchhistorycontentbyuserid.Port,
	contentRepo getallcontents.Port,
	scorer scoring.Port,
) Service {
	return &service{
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

	return &Response{
		UserId:              request.UserId,
		RecommendedContents: finalResults,
	}, nil

}
