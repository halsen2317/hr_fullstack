package router

import (
	"web-gin-service/internal/handler"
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

		// public routes
		authH := handler.NewAuthHandler()
		auth := api.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
		}

		// HR routes (JWT required, role=hr)
		hr := api.Group("/hr")
		hr.Use(middleware.JWTAuth("hr"))
		{
			// to be implemented in later stages
			_ = hr
		}

		// Candidate routes (JWT required, role=candidate)
		candidate := api.Group("/candidate")
		candidate.Use(middleware.JWTAuth("candidate"))
		{
			// to be implemented in later stages
			_ = candidate
		}
	}
}
