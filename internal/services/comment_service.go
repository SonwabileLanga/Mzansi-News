package services

import (
	"database/sql"
	"fmt"
	"mzansi-news/internal/models"
)

type CommentService struct {
	db *sql.DB
}

func NewCommentService(db *sql.DB) *CommentService {
	return &CommentService{db: db}
}

func (s *CommentService) CreateComment(req models.CommentCreateRequest, userID int) (*models.Comment, error) {
	query := `
		INSERT INTO comments (post_id, user_id, parent_id, content)
		VALUES ($1, $2, $3, $4)
		RETURNING id, post_id, user_id, parent_id, content, is_approved, created_at, updated_at`

	var comment models.Comment
	err := s.db.QueryRow(query, req.PostID, userID, req.ParentID, req.Content).
		Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.ParentID, &comment.Content, &comment.IsApproved, &comment.CreatedAt, &comment.UpdatedAt)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return &comment, nil
}

func (s *CommentService) GetCommentsByPostID(postID int) ([]models.Comment, error) {
	query := `
		SELECT c.id, c.post_id, c.user_id, c.parent_id, c.content, c.is_approved, c.created_at, c.updated_at,
			   u.username, u.first_name, u.last_name
		FROM comments c
		LEFT JOIN users u ON c.user_id = u.id
		WHERE c.post_id = $1 AND c.parent_id IS NULL
		ORDER BY c.created_at DESC`

	rows, err := s.db.Query(query, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		var username, firstName, lastName sql.NullString

		err := rows.Scan(
			&comment.ID, &comment.PostID, &comment.UserID, &comment.ParentID, &comment.Content,
			&comment.IsApproved, &comment.CreatedAt, &comment.UpdatedAt,
			&username, &firstName, &lastName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}

		// Set user info
		if username.Valid {
			comment.User = &models.User{
				ID:        comment.UserID,
				Username:  username.String,
				FirstName: firstName.String,
				LastName:  lastName.String,
			}
		}

		// Get replies
		replies, err := s.getCommentReplies(comment.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get comment replies: %w", err)
		}
		comment.Replies = replies

		comments = append(comments, comment)
	}

	return comments, nil
}

func (s *CommentService) UpdateComment(id int, req models.CommentUpdateRequest) (*models.Comment, error) {
	query := `
		UPDATE comments 
		SET content = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
		RETURNING id, post_id, user_id, parent_id, content, is_approved, created_at, updated_at`

	var comment models.Comment
	err := s.db.QueryRow(query, req.Content, id).
		Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.ParentID, &comment.Content, &comment.IsApproved, &comment.CreatedAt, &comment.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("comment not found")
		}
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}

	return &comment, nil
}

func (s *CommentService) DeleteComment(id int) error {
	_, err := s.db.Exec("DELETE FROM comments WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}
	return nil
}

func (s *CommentService) ApproveComment(id int) error {
	_, err := s.db.Exec("UPDATE comments SET is_approved = true WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to approve comment: %w", err)
	}
	return nil
}

func (s *CommentService) getCommentReplies(parentID int) ([]models.Comment, error) {
	query := `
		SELECT c.id, c.post_id, c.user_id, c.parent_id, c.content, c.is_approved, c.created_at, c.updated_at,
			   u.username, u.first_name, u.last_name
		FROM comments c
		LEFT JOIN users u ON c.user_id = u.id
		WHERE c.parent_id = $1
		ORDER BY c.created_at ASC`

	rows, err := s.db.Query(query, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var replies []models.Comment
	for rows.Next() {
		var comment models.Comment
		var username, firstName, lastName sql.NullString

		err := rows.Scan(
			&comment.ID, &comment.PostID, &comment.UserID, &comment.ParentID, &comment.Content,
			&comment.IsApproved, &comment.CreatedAt, &comment.UpdatedAt,
			&username, &firstName, &lastName,
		)
		if err != nil {
			return nil, err
		}

		// Set user info
		if username.Valid {
			comment.User = &models.User{
				ID:        comment.UserID,
				Username:  username.String,
				FirstName: firstName.String,
				LastName:  lastName.String,
			}
		}

		replies = append(replies, comment)
	}

	return replies, nil
}
