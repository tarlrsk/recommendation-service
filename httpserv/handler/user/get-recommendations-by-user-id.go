package userhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	getrecommendationscontentbyuserid "github.com/tarlrsk/rec-service/internal/service/user/get-recommendations-content-by-user-id"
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
