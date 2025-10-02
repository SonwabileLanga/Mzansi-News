package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handlers) HomePage(c *gin.Context) {
	// Get recent posts for homepage
	posts, err := h.postService.GetPosts(1, 10, "published")
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Failed to load posts",
		})
		return
	}

	// Fetch news articles
	newsArticles, err := h.newsService.FetchAllNews()
	if err != nil {
		// If news fetching fails, use sample news
		newsArticles = h.newsService.CreateSampleNews()
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "Mzansi News - Latest News",
		"posts": posts.Posts,
		"news":  newsArticles,
	})
}

func (h *Handlers) LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Login - Mzansi News",
	})
}

func (h *Handlers) RegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{
		"title": "Register - Mzansi News",
	})
}

func (h *Handlers) PostDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"error": "Invalid post ID",
		})
		return
	}

	post, err := h.postService.GetPostByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"error": "Post not found",
		})
		return
	}

	c.HTML(http.StatusOK, "post_detail.html", gin.H{
		"title": post.Title,
		"post":  post,
	})
}

func (h *Handlers) AdminDashboard(c *gin.Context) {
	// Get dashboard statistics
	posts, err := h.postService.GetPosts(1, 5, "")
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Failed to load dashboard data",
		})
		return
	}

	categories, err := h.categoryService.GetCategories()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Failed to load categories",
		})
		return
	}

	tags, err := h.tagService.GetTags()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Failed to load tags",
		})
		return
	}

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title":      "Admin Dashboard - Mzansi News",
		"posts":      posts.Posts,
		"categories": categories,
		"tags":       tags,
	})
}
