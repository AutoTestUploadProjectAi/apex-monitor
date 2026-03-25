package routes

import (
	"github.com/gin-gonic/gin"
	"apex-monitor/src/controllers"
	"apex-monitor/src/middleware"
	"apex-monitor/src/utils/logger"
)

// SetupMetricRoutes sets up the metric-related routes for the application
func SetupMetricRoutes(router *gin.RouterGroup) {
	metricController := controllers.NewMetricController()

	// Apply authentication middleware to all metric routes
	router.Use(middleware.AuthMiddleware())

	// Define metric routes
	router.GET("/metrics", metricController.GetMetrics)
	router.GET("/metrics/:id", metricController.GetMetric)
	router.POST("/metrics", metricController.CreateMetric)
	router.PUT("/metrics/:id", metricController.UpdateMetric)
	router.DELETE("/metrics/:id", metricController.DeleteMetric)
}
