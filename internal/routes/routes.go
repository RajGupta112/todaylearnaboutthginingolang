package routes

import (
	"ginmastery/internal/handlers"

	"github.com/gin-gonic/gin"
)

func RegisteredRoutes() *gin.Engine {

	r := gin.Default()

	r.GET("/health", handlers.HealthCheck)

	api := r.Group("/api")
	{
		api.GET("/users", handlers.GetUsers)
		api.POST("/createuser", handlers.CreateUser)
	}

	return r
}
