package routes

import (
	"business-chatbot/cmd/cli/viper"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes() *gin.Engine {
	if viper.ENV().Server.Mode == "development" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	v1 := router.Group("/v1/api")
	{
		monitoring := v1.Group("/monitoring")
		{
			NewMonitoringRoutes().RegisterRoutes(monitoring)
		}
	}

	return router
}
