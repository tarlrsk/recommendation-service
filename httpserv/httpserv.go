package httpserv

import (
	"github.com/gin-gonic/gin"
	"github.com/tarlrsk/rec-service/httpserv/router"
	"github.com/tarlrsk/rec-service/lib/gins/middleware"
)

func Run() {
	r := gin.Default()

	r.Use(middleware.Error())

	router.BindGetRecommendationsByUserIdRoute(r)

	r.Run()
}
