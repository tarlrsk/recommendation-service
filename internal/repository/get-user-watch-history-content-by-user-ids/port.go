package getuserwatchhistorycontentbyuserids

import (
	"context"

	"github.com/tarlrsk/rec-service/internal/domain"
)

type Port interface {
	Execute(ctx context.Context, request Request) (map[int64][]domain.UserWatchHistoryJoinContent, error)
}

type Request struct {
	UserIds []int64
}
