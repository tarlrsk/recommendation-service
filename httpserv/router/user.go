package router

import (
	"github.com/gin-gonic/gin"
	userhandler "github.com/tarlrsk/rec-service/httpserv/handler/user"
	"github.com/tarlrsk/rec-service/infrastructure"
	"github.com/tarlrsk/rec-service/internal/model-client/scoring"
	getallcontents "github.com/tarlrsk/rec-service/internal/repository/get-all-contents"
	getuserbyid "github.com/tarlrsk/rec-service/internal/repository/get-user-by-id"
	getuserwatchhistorycontentbyuserid "github.com/tarlrsk/rec-service/internal/repository/get-user-watch-history-content-by-user-id"
	"github.com/tarlrsk/rec-service/internal/repository/redis"
	getrecommendationscontentbyuserid "github.com/tarlrsk/rec-service/internal/service/user/get-recommendations-content-by-user-id"
)

func BindGetRecommendationsByUserIdRoute(r *gin.Engine) {
	redisRepo := redis.NewAdaptor(infrastructure.RDB)
	getUserProfileRepo := getuserbyid.NewAdaptorPG(infrastructure.DB)
	getUserWatchHistoryContentRepo := getuserwatchhistorycontentbyuserid.NewAdaptorPG(infrastructure.DB)
	getAllContentsRepo := getallcontents.NewAdaptorPG(infrastructure.DB)

	calculateScoreModel := scoring.NewAdaptor()

	service := getrecommendationscontentbyuserid.New(
		redisRepo,
		getUserProfileRepo,
		getUserWatchHistoryContentRepo,
		getAllContentsRepo,
		calculateScoreModel,
	)
	handler := userhandler.NewGetRecommendationsByUserIdHandler(service)
	r.GET("/users/:user_id/recommendations", handler.Handle)
}
