package services

import (
	"database/sql"
	"fmt"
	"mzansi-news/internal/models"
	"strings"
)

type PostService struct {
	db *sql.DB
}

func NewPostService(db *sql.DB) *PostService {
	return &PostService{db: db}
}

func (s *PostService) CreatePost(req models.PostCreateRequest, authorID int) (*models.Post, error) {
	slug := s.generateSlug(req.Title)
	
	query := `
		INSERT INTO posts (title, slug, content, excerpt, featured_image, author_id, category_id, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, title, slug, content, excerpt, featured_image, author_id, category_id, status, created_at, updated_at`

	var post models.Post
	err := s.db.QueryRow(query, req.Title, slug, req.Content, req.Excerpt, req.FeaturedImage, authorID, req.CategoryID, req.Status).
		Scan(&post.ID, &post.Title, &post.Slug, &post.Content, &post.Excerpt, &post.FeaturedImage, &post.AuthorID, &post.CategoryID, &post.Status, &post.CreatedAt, &post.UpdatedAt)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	// Add tags if provided
	if len(req.Tags) > 0 {
		if err := s.addTagsToPost(post.ID, req.Tags); err != nil {
			return nil, fmt.Errorf("failed to add tags to post: %w", err)
		}
	}

	return &post, nil
}

func (s *PostService) GetPostByID(id int) (*models.Post, error) {
	query := `
		SELECT p.id, p.title, p.slug, p.content, p.excerpt, p.featured_image, p.author_id, p.category_id, p.status, p.published_at, p.created_at, p.updated_at,
			   u.username, u.first_name, u.last_name,
			   c.name as category_name
		FROM posts p
		LEFT JOIN users u ON p.author_id = u.id
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.id = $1`

	var post models.Post
	var authorUsername, authorFirstName, authorLastName sql.NullString
	var categoryName sql.NullString

	err := s.db.QueryRow(query, id).Scan(
		&post.ID, &post.Title, &post.Slug, &post.Content, &post.Excerpt, &post.FeaturedImage,
		&post.AuthorID, &post.CategoryID, &post.Status, &post.PublishedAt, &post.CreatedAt, &post.UpdatedAt,
		&authorUsername, &authorFirstName, &authorLastName, &categoryName,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("post not found")
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	// Set author info
	if authorUsername.Valid {
		post.Author = &models.User{
			ID:        post.AuthorID,
			Username:  authorUsername.String,
			FirstName: authorFirstName.String,
			LastName:  authorLastName.String,
		}
	}

	// Set category info
	if categoryName.Valid && post.CategoryID != nil {
		post.Category = &models.Category{
			ID:   *post.CategoryID,
			Name: categoryName.String,
		}
	}

	// Get tags
	tags, err := s.getPostTags(post.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get post tags: %w", err)
	}
	post.Tags = tags

	return &post, nil
}

func (s *PostService) GetPosts(page, perPage int, status string) (*models.PostListResponse, error) {
	offset := (page - 1) * perPage
	
	// Count total posts
	countQuery := "SELECT COUNT(*) FROM posts"
	if status != "" {
		countQuery += " WHERE status = $1"
	}
	
	var total int
	var err error
	if status != "" {
		err = s.db.QueryRow(countQuery, status).Scan(&total)
	} else {
		err = s.db.QueryRow(countQuery).Scan(&total)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to count posts: %w", err)
	}

	// Get posts
	query := `
		SELECT p.id, p.title, p.slug, p.content, p.excerpt, p.featured_image, p.author_id, p.category_id, p.status, p.published_at, p.created_at, p.updated_at,
			   u.username, u.first_name, u.last_name,
			   c.name as category_name
		FROM posts p
		LEFT JOIN users u ON p.author_id = u.id
		LEFT JOIN categories c ON p.category_id = c.id`

	if status != "" {
		query += " WHERE p.status = $1"
		query += " ORDER BY p.created_at DESC LIMIT $2 OFFSET $3"
	} else {
		query += " ORDER BY p.created_at DESC LIMIT $1 OFFSET $2"
	}

	var rows *sql.Rows
	if status != "" {
		rows, err = s.db.Query(query, status, perPage, offset)
	} else {
		rows, err = s.db.Query(query, perPage, offset)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to get posts: %w", err)
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		var authorUsername, authorFirstName, authorLastName sql.NullString
		var categoryName sql.NullString

		err := rows.Scan(
			&post.ID, &post.Title, &post.Slug, &post.Content, &post.Excerpt, &post.FeaturedImage,
			&post.AuthorID, &post.CategoryID, &post.Status, &post.PublishedAt, &post.CreatedAt, &post.UpdatedAt,
			&authorUsername, &authorFirstName, &authorLastName, &categoryName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}

		// Set author info
		if authorUsername.Valid {
			post.Author = &models.User{
				ID:        post.AuthorID,
				Username:  authorUsername.String,
				FirstName: authorFirstName.String,
				LastName:  authorLastName.String,
			}
		}

		// Set category info
		if categoryName.Valid && post.CategoryID != nil {
			post.Category = &models.Category{
				ID:   *post.CategoryID,
				Name: categoryName.String,
			}
		}

		posts = append(posts, post)
	}

	totalPages := (total + perPage - 1) / perPage

	return &models.PostListResponse{
		Posts:      posts,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

func (s *PostService) UpdatePost(id int, req models.PostUpdateRequest) (*models.Post, error) {
	// Build dynamic update query
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Title != "" {
		setParts = append(setParts, fmt.Sprintf("title = $%d", argIndex))
		args = append(args, req.Title)
		argIndex++
	}

	if req.Content != "" {
		setParts = append(setParts, fmt.Sprintf("content = $%d", argIndex))
		args = append(args, req.Content)
		argIndex++
	}

	if req.Excerpt != "" {
		setParts = append(setParts, fmt.Sprintf("excerpt = $%d", argIndex))
		args = append(args, req.Excerpt)
		argIndex++
	}

	if req.FeaturedImage != "" {
		setParts = append(setParts, fmt.Sprintf("featured_image = $%d", argIndex))
		args = append(args, req.FeaturedImage)
		argIndex++
	}

	if req.CategoryID != nil {
		setParts = append(setParts, fmt.Sprintf("category_id = $%d", argIndex))
		args = append(args, *req.CategoryID)
		argIndex++
	}

	if req.Status != "" {
		setParts = append(setParts, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, req.Status)
		argIndex++
	}

	if len(setParts) == 0 {
		return s.GetPostByID(id)
	}

	setParts = append(setParts, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, id)

	query := fmt.Sprintf("UPDATE posts SET %s WHERE id = $%d RETURNING id, title, slug, content, excerpt, featured_image, author_id, category_id, status, published_at, created_at, updated_at", 
		strings.Join(setParts, ", "), argIndex)

	var post models.Post
	err := s.db.QueryRow(query, args...).Scan(
		&post.ID, &post.Title, &post.Slug, &post.Content, &post.Excerpt, &post.FeaturedImage,
		&post.AuthorID, &post.CategoryID, &post.Status, &post.PublishedAt, &post.CreatedAt, &post.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("post not found")
		}
		return nil, fmt.Errorf("failed to update post: %w", err)
	}

	// Update tags if provided
	if len(req.Tags) > 0 {
		// Remove existing tags
		if _, err := s.db.Exec("DELETE FROM post_tags WHERE post_id = $1", id); err != nil {
			return nil, fmt.Errorf("failed to remove existing tags: %w", err)
		}
		// Add new tags
		if err := s.addTagsToPost(id, req.Tags); err != nil {
			return nil, fmt.Errorf("failed to add new tags: %w", err)
		}
	}

	return &post, nil
}

func (s *PostService) DeletePost(id int) error {
	_, err := s.db.Exec("DELETE FROM posts WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}
	return nil
}

func (s *PostService) generateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "&", "and")
	// Add more slug generation logic as needed
	return slug
}

func (s *PostService) addTagsToPost(postID int, tagIDs []int) error {
	for _, tagID := range tagIDs {
		_, err := s.db.Exec("INSERT INTO post_tags (post_id, tag_id) VALUES ($1, $2)", postID, tagID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *PostService) getPostTags(postID int) ([]models.Tag, error) {
	query := `
		SELECT t.id, t.name, t.created_at
		FROM tags t
		JOIN post_tags pt ON t.id = pt.tag_id
		WHERE pt.post_id = $1`

	rows, err := s.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var tag models.Tag
		err := rows.Scan(&tag.ID, &tag.Name, &tag.CreatedAt)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}

	return tags, nil
}
