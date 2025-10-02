package routes

import (
	"mzansi-news/internal/handlers"
	"mzansi-news/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(router *gin.Engine, h *handlers.Handlers) {
	// Public routes
	router.GET("/", h.HomePage)
	router.GET("/posts", h.GetPosts)
	router.GET("/posts/:id", h.PostDetail)
	router.GET("/categories", h.GetCategories)
	router.GET("/tags", h.GetTags)
	router.GET("/posts/:id/comments", h.GetCommentsByPost)

	// Auth routes
	router.GET("/auth/login", h.LoginPage)
	router.GET("/auth/register", h.RegisterPage)
	auth := router.Group("/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
		auth.GET("/profile", middleware.AuthRequired(), h.GetProfile)
	}

	// Protected routes
	api := router.Group("/api")
	api.Use(middleware.AuthRequired())
	{
		// Posts
		api.POST("/posts", h.CreatePost)
		api.PUT("/posts/:id", h.UpdatePost)
		api.DELETE("/posts/:id", h.DeletePost)

		// Comments
		api.POST("/comments", h.CreateComment)
		api.PUT("/comments/:id", h.UpdateComment)
		api.DELETE("/comments/:id", h.DeleteComment)

		// Admin routes
		admin := api.Group("/admin")
		admin.Use(middleware.AdminRequired())
		{
			// Categories
			admin.POST("/categories", h.CreateCategory)
			admin.PUT("/categories/:id", h.UpdateCategory)
			admin.DELETE("/categories/:id", h.DeleteCategory)

			// Tags
			admin.POST("/tags", h.CreateTag)
			admin.DELETE("/tags/:id", h.DeleteTag)

			// Comments
			admin.POST("/comments/:id/approve", h.ApproveComment)

			// Admin dashboard
			admin.GET("/dashboard", h.AdminDashboard)
		}
	}
}
