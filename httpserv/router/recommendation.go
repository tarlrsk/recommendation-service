package router

import (
	"github.com/gin-gonic/gin"
	recommendationhandler "github.com/tarlrsk/rec-service/httpserv/handler/recommendation"
	"github.com/tarlrsk/rec-service/infrastructure"
	"github.com/tarlrsk/rec-service/internal/model-client/scoring"
	getallcontents "github.com/tarlrsk/rec-service/internal/repository/get-all-contents"
	getuserwatchhistorycontentbyuserids "github.com/tarlrsk/rec-service/internal/repository/get-user-watch-history-content-by-user-ids"
	searchusers "github.com/tarlrsk/rec-service/internal/repository/search-users.go"
	getrecommendationsbatch "github.com/tarlrsk/rec-service/internal/service/recommendation/get-recommendations-batch"
)

func BindGetRecommendationBatch(r *gin.Engine) {
	getUserProfileRepo := searchusers.NewAdaptorPG(infrastructure.DB)
	getUserWatchHistoryContentRepo := getuserwatchhistorycontentbyuserids.NewAdaptorPG(infrastructure.DB)
	getAllContentsRepo := getallcontents.NewAdaptorPG(infrastructure.DB)

	calculateScoreModel := scoring.NewAdaptor()

	service := getrecommendationsbatch.New(
		getUserProfileRepo,
		getUserWatchHistoryContentRepo,
		getAllContentsRepo,
		calculateScoreModel,
	)
	handler := recommendationhandler.NewGetRecommendationsBatchHandler(service)
	r.GET("/recommendations/batch", handler.Handle)
}
