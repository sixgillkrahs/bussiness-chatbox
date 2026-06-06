package routes

import (
	"business-chatbot/internal/controllers"

	"github.com/gin-gonic/gin"
)

type MonitoringRoutes struct {
	monitoringCon *controllers.MonitoringController
}

func NewMonitoringRoutes() *MonitoringRoutes {
	return &MonitoringRoutes{}
}

func (m *MonitoringRoutes) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/health", controllers.NewMonitoringController().GetHeath)
	router.GET("/readiness", controllers.NewMonitoringController().GetReadiness)
	router.GET("/liveness", controllers.NewMonitoringController().GetLiveness)
	router.GET("/simulate-error", controllers.NewMonitoringController().SimulateError)
}
