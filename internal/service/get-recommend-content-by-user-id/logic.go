package getrecommendcontentbyuserid

import (
	"sort"

	"github.com/tarlrsk/rec-service/internal/domain"
)

func (s *service) calculateGenrePreferences(history []domain.UserWatchHistoryJoinContent) map[string]float64 {
	if len(history) == 0 {
		return map[string]float64{}
	}

	counts := make(map[string]float64)
	for _, h := range history {
		counts[h.Genre]++
	}

	total := float64(len(history))
	prefs := make(map[string]float64)
	for genre, count := range counts {
		prefs[genre] = count / total
	}
	return prefs
}

func (s *service) rankByModelScore(items []domain.ScoredContent, limit int) []RecommendedContent {
	sort.Slice(items, func(i, j int) bool {
		return items[i].Score > items[j].Score
	})

	if len(items) > limit {
		items = items[:limit]
	}

	res := make([]RecommendedContent, len(items))
	for i, v := range items {
		res[i] = RecommendedContent{
			ContentId:       v.Content.Id,
			Title:           v.Content.Title,
			Genre:           v.Content.Genre,
			PopularityScore: v.Content.PopularityScore,
			Score:           v.Score,
		}
	}
	return res
}

func (s *service) rankByPopularity(items []domain.Content, limit int) []RecommendedContent {
	sort.Slice(items, func(i, j int) bool {
		return items[i].PopularityScore > items[j].PopularityScore
	})
	if len(items) > limit {
		items = items[:limit]
	}
	res := make([]RecommendedContent, len(items))
	for i, v := range items {
		res[i] = RecommendedContent{
			ContentId:       v.Id,
			Title:           v.Title,
			Genre:           v.Genre,
			PopularityScore: v.PopularityScore,
		}
	}
	return res
}
