package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tarlrsk/rec-service/lib/errs"
)

func Timeout(duration time.Duration) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		timeoutCtx, cancel := context.WithTimeout(ctx.Request.Context(), duration)
		defer cancel()

		ctx.Request = ctx.Request.WithContext(timeoutCtx)

		done := make(chan struct{}, 1)

		go func() {
			ctx.Next()
			done <- struct{}{}
		}()

		select {
		case <-done:
			return
		case <-timeoutCtx.Done():
			ctx.Abort()
			_ = ctx.Error(errs.NewGatewayTimeoutError())
		}
	}
}
