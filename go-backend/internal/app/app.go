package app

import (
	"business-chatbot/cmd/cli/viper"
	"business-chatbot/internal/middlewares"
	"business-chatbot/internal/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func setupMiddleware(app *gin.Engine) {
	// 	//security
	app.Use(middlewares.RequestId())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{viper.ENV().Cors.FrontendEndpoint},
		AllowCredentials: true,
	}))

	//performance
	app.Use(middlewares.BodyLimit(10 * 1024)) //10kb
}

func NewApp() *gin.Engine {
	app := routes.RegisterRoutes()

	// router.
	// router.Use(gin.Logger())
	// router.Use(gin.Recovery())

	setupMiddleware(app)

	return app
}
