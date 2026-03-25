package routes

import (
	"github.com/gin-gonic/gin"
	"apex-monitor/src/controllers"
	"apex-monitor/src/middleware"
	"apex-monitor/src/utils"
)

// SetupDashboardRoutes sets up the dashboard related routes
func SetupDashboardRoutes(router *gin.Engine) {
	router.Use(middleware.AuthMiddleware())
	dashboardRoutes := router.Group("/dashboard")
	{
		dashboardRoutes.GET("/", controllers.GetDashboard)
		dashboardRoutes.GET("/metrics", controllers.GetDashboardMetrics)
	}
}
