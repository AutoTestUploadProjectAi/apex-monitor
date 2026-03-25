package main

import (
	"apex-monitor/src/controllers"
	"apex-monitor/src/middleware"
	"apex-monitor/src/routes"
	"apex-monitor/src/utils"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	routes.MetricRoutes(r)
	routes.DashboardRoutes(r)

	r.Use(middleware.AuthMiddleware())
	r.Use(middleware.ErrorHandlerMiddleware())

	utils.InitLogger()
	utils.InitConfig()

	r.Run("0.0.0.0:8080")
}
