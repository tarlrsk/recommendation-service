package getrecommendationsbatch

import (
	"context"
	"sync"
	"time"

	"github.com/tarlrsk/rec-service/internal/model-client/scoring"
	getallcontents "github.com/tarlrsk/rec-service/internal/repository/get-all-contents"
	getuserwatchhistorycontentbyuserids "github.com/tarlrsk/rec-service/internal/repository/get-user-watch-history-content-by-user-ids"
	searchusers "github.com/tarlrsk/rec-service/internal/repository/search-users.go"
	"github.com/tarlrsk/rec-service/lib/errs"
)

type service struct {
	getUserRepo searchusers.Port
	historyRepo getuserwatchhistorycontentbyuserids.Port
	contentRepo getallcontents.Port
	scorer      scoring.Port
}

func New(
	getUserRepo searchusers.Port,
	historyRepo getuserwatchhistorycontentbyuserids.Port,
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

func (s *service) Execute(ctx context.Context, request Request) (*Response, error) {
	startTime := time.Now()

	userData, err := s.getUserRepo.Execute(ctx, searchusers.Request{Page: request.Page, Limit: request.Limit})
	if err != nil {
		return nil, err
	}

	userIds := make([]int64, len(userData.Users))
	for i, user := range userData.Users {
		userIds[i] = user.Id
	}

	globalPool, err := s.contentRepo.Execute(ctx, getallcontents.Request{Limit: 500})
	if err != nil {
		return nil, err
	}

	historyMap, err := s.historyRepo.Execute(ctx, getuserwatchhistorycontentbyuserids.Request{
		UserIds: userIds,
	})
	if err != nil {
		return nil, err
	}

	const defaultContentLimit = 10
	const numWorkers = 5

	var wg sync.WaitGroup
	resultsChan := make(chan UserRecommendation, len(userIds))

	jobsChan := make(chan int64, len(userIds))
	for _, uid := range userIds {
		jobsChan <- uid
	}
	close(jobsChan)

	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for userId := range jobsChan {

				userHistory := historyMap[userId]

				status := "success"
				var errorCode, errorMessage string

				rec, err := s.processSingleUser(ctx, userHistory, globalPool, defaultContentLimit)
				if err != nil {
					status = "failed"
					if e, ok := err.(errs.Error); ok {
						errorCode = e.Code()
						errorMessage = e.Message()
					}
				}

				resultsChan <- UserRecommendation{
					UserId:          userId,
					Recommendations: rec,
					Status:          status,
					ErrorCode:       errorCode,
					ErrorMessage:    errorMessage,
				}
			}
		}()
	}

	wg.Wait()
	close(resultsChan)

	var userResults []UserRecommendation
	successCount := 0
	failedCount := 0

	for res := range resultsChan {
		userResults = append(userResults, res)
		if res.Status == "success" {
			successCount++
		} else {
			failedCount++
		}
	}

	finalResponse := Response{
		Page:       request.Page,
		Limit:      request.Limit,
		TotalUsers: userData.TotalUsers,
		Results:    userResults,
		Summary: Summary{
			SuccessCount:     successCount,
			FailedCount:      failedCount,
			ProcessingTimeMs: int(time.Since(startTime).Milliseconds()),
		},
		Metadata: Metadata{
			GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		},
	}

	return &finalResponse, nil
}
