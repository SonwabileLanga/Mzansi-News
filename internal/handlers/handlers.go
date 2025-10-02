package handlers

import (
	"database/sql"
	"mzansi-news/internal/config"
	"mzansi-news/internal/services"
)

type Handlers struct {
	userService    *services.UserService
	postService    *services.PostService
	categoryService *services.CategoryService
	tagService     *services.TagService
	commentService *services.CommentService
	newsService    *services.NewsService
	config         *config.Config
}

func New(db *sql.DB, cfg *config.Config) *Handlers {
	return &Handlers{
		userService:     services.NewUserService(db),
		postService:     services.NewPostService(db),
		categoryService: services.NewCategoryService(db),
		tagService:      services.NewTagService(db),
		commentService:  services.NewCommentService(db),
		newsService:     services.NewNewsService(),
		config:          cfg,
	}
}
