package userhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	getrecommendationscontentbyuserid "github.com/tarlrsk/rec-service/internal/service/user/get-recommendations-content-by-user-id"
	"github.com/tarlrsk/rec-service/lib/errs"
)

type GetRecommendationsByUserIdHandler struct {
	service getrecommendationscontentbyuserid.Service
}

func NewGetRecommendationsByUserIdHandler(service getrecommendationscontentbyuserid.Service) *GetRecommendationsByUserIdHandler {
	return &GetRecommendationsByUserIdHandler{
		service: service,
	}
}

func (h *GetRecommendationsByUserIdHandler) Handle(ctx *gin.Context) {
	var req getrecommendationscontentbyuserid.Request
	if err := ctx.ShouldBindUri(&req); err != nil {
		ctx.Error(errs.NewBadRequestError(errs.FormatValidationError(err)))
		return
	}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.Error(errs.NewBadRequestError(errs.FormatValidationError(err)))
		return
	}

	if req.Limit == 0 {
		req.Limit = 10
	}

	resp, err := h.service.Execute(req, ctx)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}
