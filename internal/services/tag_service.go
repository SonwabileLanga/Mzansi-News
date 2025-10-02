package services

import (
	"database/sql"
	"fmt"
	"mzansi-news/internal/models"
)

type TagService struct {
	db *sql.DB
}

func NewTagService(db *sql.DB) *TagService {
	return &TagService{db: db}
}

func (s *TagService) CreateTag(req models.TagCreateRequest) (*models.Tag, error) {
	query := `
		INSERT INTO tags (name)
		VALUES ($1)
		RETURNING id, name, created_at`

	var tag models.Tag
	err := s.db.QueryRow(query, req.Name).
		Scan(&tag.ID, &tag.Name, &tag.CreatedAt)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create tag: %w", err)
	}

	return &tag, nil
}

func (s *TagService) GetTags() ([]models.Tag, error) {
	query := `SELECT id, name, created_at FROM tags ORDER BY name`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var tag models.Tag
		err := rows.Scan(&tag.ID, &tag.Name, &tag.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tag: %w", err)
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

func (s *TagService) GetTagByID(id int) (*models.Tag, error) {
	query := `SELECT id, name, created_at FROM tags WHERE id = $1`
	
	var tag models.Tag
	err := s.db.QueryRow(query, id).Scan(&tag.ID, &tag.Name, &tag.CreatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("tag not found")
		}
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}

	return &tag, nil
}

func (s *TagService) DeleteTag(id int) error {
	_, err := s.db.Exec("DELETE FROM tags WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete tag: %w", err)
	}
	return nil
}
