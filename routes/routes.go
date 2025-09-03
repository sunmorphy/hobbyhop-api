package routes

import (
	"hobbyhop-api/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		// Health check endpoint
		api.GET("/health", handlers.HealthCheck)
		
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.RegisterUser)
			auth.POST("/login", handlers.LoginUser)
		}

		// User routes
		users := api.Group("/users")
		{
			users.GET("/:id", handlers.GetUserProfile)
			users.PUT("/:id", handlers.UpdateUserProfile)
			users.GET("/:user_id/interests", handlers.GetUserInterests)
			users.POST("/:user_id/interests", handlers.AddUserInterest)
			users.DELETE("/:user_id/interests/:hobby_id", handlers.RemoveUserInterest)
		}

		// Hobby routes
		hobbies := api.Group("/hobbies")
		{
			hobbies.GET("", handlers.GetHobbies)
			hobbies.POST("", handlers.CreateHobby) // Admin only
		}

		// Event routes
		events := api.Group("/events")
		{
			events.GET("", handlers.GetEvents)
			events.POST("", handlers.CreateEvent)
			events.GET("/:id", handlers.GetEvent)
			events.POST("/:id/join", handlers.JoinEvent)
			events.DELETE("/:id/leave", handlers.LeaveEvent)
		}

		// Image upload routes
		api.POST("/upload/image", handlers.UploadImage)
		api.GET("/imagekit/auth", handlers.GetImageKitAuthParams)

		// Auth middleware will be applied to protected routes
		protected := api.Group("/")
		// protected.Use(middleware.AuthMiddleware())
		{
			// Dashboard
			protected.GET("/dashboard", handlers.GetDashboard)
		}
	}
}