package recommendationhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	getrecommendationsbatch "github.com/tarlrsk/rec-service/internal/service/recommendation/get-recommendations-batch"
	"github.com/tarlrsk/rec-service/lib/errs"
)

type GetRecommendationsBatchHandler struct {
	service getrecommendationsbatch.Service
}

func NewGetRecommendationsBatchHandler(service getrecommendationsbatch.Service) *GetRecommendationsBatchHandler {
	return &GetRecommendationsBatchHandler{
		service: service,
	}
}

func (h *GetRecommendationsBatchHandler) Handle(ctx *gin.Context) {
	var req getrecommendationsbatch.Request
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.Error(errs.NewBadRequestError(errs.FormatValidationError(err)))
		return
	}

	if req.Limit == 0 {
		req.Limit = 20
	}

	if req.Page == 0 {
		req.Page = 1
	}

	resp, err := h.service.Execute(ctx, req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}
