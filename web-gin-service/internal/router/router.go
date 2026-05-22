package router

import (
	"web-gin-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.Use(middleware.CORS())

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// public routes (to be implemented)
		// auth := api.Group("/auth")

		// hr routes (JWT required, role=HR)
		// hr := api.Group("/hr")
		// hr.Use(middleware.JWTAuth("hr"))

		// candidate routes (JWT required, role=candidate)
		// candidate := api.Group("/candidate")
		// candidate.Use(middleware.JWTAuth("candidate"))
	}
}
