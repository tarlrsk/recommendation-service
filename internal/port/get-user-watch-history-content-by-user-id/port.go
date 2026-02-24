package getuserwatchhistorycontentbyuserid

import (
	"context"

	"github.com/tarlrsk/rec-service/internal/domain"
)

type Port interface {
	Execute(request Request, ctx context.Context) ([]Response, error)
}

type Request struct {
	UserId int64
}

type Response = domain.UserWatchHistoryJoinContent
