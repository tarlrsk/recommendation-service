package getrecommendationsbatch

import (
	"context"
	"sort"

	"github.com/tarlrsk/rec-service/internal/domain"
	"github.com/tarlrsk/rec-service/internal/model-client/scoring"
)

func (s *service) processSingleUser(
	ctx context.Context,
	history []domain.UserWatchHistoryJoinContent,
	globalPool []domain.Content,
	limit int,
) ([]RecommendedContent, error) {

	unwatched := s.filterWatched(history, globalPool, limit*2)

	genrePrefs := s.calculateGenrePreferences(history)

	scoredItems, err := s.scorer.Execute(ctx, scoring.Request{
		Contents:        unwatched,
		GenrePreference: genrePrefs,
	})
	if err != nil {
		return nil, err
	}

	var finalCandidates []RecommendedContent

	sort.Slice(scoredItems, func(i, j int) bool {
		return scoredItems[i].Score > scoredItems[j].Score
	})

	n := min(len(scoredItems), limit)
	for i := range n {
		finalCandidates = append(finalCandidates, RecommendedContent{
			ContentId:       scoredItems[i].Content.Id,
			Title:           scoredItems[i].Content.Title,
			Genre:           scoredItems[i].Content.Genre,
			PopularityScore: scoredItems[i].Content.PopularityScore,
			Score:           scoredItems[i].Score,
		})
	}

	return finalCandidates, nil
}

func (s *service) filterWatched(history []domain.UserWatchHistoryJoinContent, globalPool []domain.Content, needed int) []domain.Content {
	watchedMap := make(map[int64]struct{})
	for _, h := range history {
		watchedMap[h.ContentId] = struct{}{}
	}

	var unwatched []domain.Content
	for _, item := range globalPool {
		if _, exists := watchedMap[item.Id]; !exists {
			unwatched = append(unwatched, item)
			if len(unwatched) >= needed {
				break
			}
		}
	}
	return unwatched
}

func (s *service) calculateGenrePreferences(history []domain.UserWatchHistoryJoinContent) map[string]float64 {
	prefs := make(map[string]float64)
	if len(history) == 0 {
		return prefs
	}

	for _, h := range history {
		prefs[h.Genre]++
	}
	total := float64(len(history))
	for g, count := range prefs {
		prefs[g] = count / total
	}
	return prefs
}
