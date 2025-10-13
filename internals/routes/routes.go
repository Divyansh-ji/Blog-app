package routes

import (
	"github.com/Divyansh-ji/Blog-app/internals/handlers"
	"github.com/Divyansh-ji/Blog-app/internals/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")

	// Public routes
	auth := api.Group("/auth")
	{
		auth.POST("/signup", handlers.SignUp)
		auth.POST("/login", handlers.Login)
		auth.POST("/logout", handlers.Logout)
	}

	// Protected routes
	protected := api.Group("/")
	protected.Use(middleware.RequireAuth())
	{
		// Users
		protected.GET("/users/me", handlers.GetProfile)

		// Posts
		protected.POST("/posts", handlers.Createpost)
		protected.GET("/posts", handlers.ReadPost)
		protected.GET("/users/:id/posts", handlers.GetAllPostsByUser)
		protected.PUT("/posts/:id", handlers.UpdatePost)
		protected.DELETE("/posts/:id", handlers.DeletePost)

		// Comments
		protected.POST("/posts/:id/comments", handlers.AddCommentToPost)
		protected.GET("/posts/:id/comments", handlers.GetCommentsByPost)
	}
}
