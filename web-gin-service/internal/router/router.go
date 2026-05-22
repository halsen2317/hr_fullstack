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

		jobH := handler.NewJobHandler()
		jobs := api.Group("/jobs")
		{
			jobs.GET("", jobH.ListPublishedJobs)
			jobs.GET("/:id", jobH.GetJobDetail)
		}

		// HR routes (JWT required, role=hr)
		hr := api.Group("/hr")
		hr.Use(middleware.JWTAuth("hr"))
		{
			hr.POST("/jobs", jobH.CreateJob)
			hr.PUT("/jobs/:id", jobH.UpdateJob)
			hr.DELETE("/jobs/:id", jobH.OfflineJob)
			hr.GET("/jobs", jobH.ListHRJobs)

			appH := handler.NewApplicationHandler()
			hr.GET("/applications", appH.ListByHR)

			aiH := handler.NewAIHandler()
			hr.POST("/ai/chat", aiH.Chat)
			hr.GET("/ai/history", aiH.GetHistory)
		}

		// Candidate routes (JWT required, role=candidate)
		candidate := api.Group("/candidate")
		candidate.Use(middleware.JWTAuth("candidate"))
		{
			candH := handler.NewCandidateHandler()
			candidate.GET("/profile", candH.GetProfile)
			candidate.PUT("/profile", candH.SaveProfile)

			resumeH := handler.NewResumeHandler()
			candidate.POST("/resume/upload-url", resumeH.GetUploadURL)
			candidate.POST("/resume", resumeH.SaveResumeRecord)
			candidate.POST("/resume/parse", resumeH.ParseResume)
			candidate.GET("/resume/:id/download", resumeH.GetDownloadURL)
			candidate.GET("/resume", resumeH.GetResumeInfo)

			appH := handler.NewApplicationHandler()
			candidate.POST("/applications", appH.Apply)
			candidate.GET("/applications/check/:job_id", appH.CheckApplied)
		}
	}
}
