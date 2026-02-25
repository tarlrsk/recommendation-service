package seeder

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func Run(db *pgxpool.Pool, redisClient *redis.Client) error {
	ctx := context.Background()

	rng := rand.New(rand.NewSource(42))

	_, err := db.Exec(ctx, "TRUNCATE users, content, user_watch_history RESTART IDENTITY CASCADE")
	if err != nil {
		return fmt.Errorf("failed to truncate: %w", err)
	}

	err = redisClient.FlushAll(ctx).Err()
	if err != nil {
		return fmt.Errorf("failed to flush redis: %w", err)
	}

	countries := []string{"US", "GB", "CA", "AU", "DE"}
	subscriptionTypes := []string{"free", "basic", "premium"}
	subWeights := []float64{0.5, 0.3, 0.2} // 50% free, 30% basic, 20% premium

	var userIDs []int64
	for i := 0; i < 20; i++ {
		var id int64
		err := db.QueryRow(ctx,
			"INSERT INTO users (age, country, subscription_type) VALUES ($1, $2, $3) RETURNING id",
			rng.Intn(48)+18, // Age between 18 and 65
			countries[rng.Intn(len(countries))],
			pickWeighted(rng, subscriptionTypes, subWeights),
		).Scan(&id)
		if err != nil {
			return err
		}
		userIDs = append(userIDs, id)
	}

	genres := []string{"action", "drama", "comedy", "thriller", "documentary"}
	var contentIDs []int64
	for i := 1; i <= 50; i++ {
		var id int64

		popularity := 100.0 / float64(i)

		err := db.QueryRow(ctx,
			"INSERT INTO content (title, genre, popularity_score) VALUES ($1, $2, $3) RETURNING id",
			fmt.Sprintf("Movie Title %d", i),
			genres[rng.Intn(len(genres))],
			popularity,
		).Scan(&id)
		if err != nil {
			return err
		}
		contentIDs = append(contentIDs, id)
	}

	for i := 0; i < 250; i++ {
		uID := userIDs[rng.Intn(len(userIDs))]
		cID := contentIDs[rng.Intn(len(contentIDs))]

		_, err := db.Exec(ctx,
			"INSERT INTO user_watch_history (user_id, content_id) VALUES ($1, $2) ON CONFLICT DO NOTHING",
			uID, cID)
		if err != nil {
			return err
		}
	}

	return nil
}

func pickWeighted(rng *rand.Rand, choices []string, weights []float64) string {
	r := rng.Float64()
	var cumulative float64
	for i, w := range weights {
		cumulative += w
		if r <= cumulative {
			return choices[i]
		}
	}
	return choices[len(choices)-1]
}
