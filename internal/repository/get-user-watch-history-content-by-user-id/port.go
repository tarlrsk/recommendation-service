package getuserwatchhistorycontentbyuserid

import (
	"context"

	"github.com/tarlrsk/rec-service/internal/domain"
)

type Port interface {
	Execute(ctx context.Context, request Request) ([]Response, error)
}

type Request struct {
	UserId int64
}

type Response = domain.UserWatchHistoryJoinContent
