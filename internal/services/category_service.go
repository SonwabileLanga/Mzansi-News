package services

import (
	"database/sql"
	"fmt"
	"mzansi-news/internal/models"
)

type CategoryService struct {
	db *sql.DB
}

func NewCategoryService(db *sql.DB) *CategoryService {
	return &CategoryService{db: db}
}

func (s *CategoryService) CreateCategory(req models.CategoryCreateRequest) (*models.Category, error) {
	query := `
		INSERT INTO categories (name, description)
		VALUES ($1, $2)
		RETURNING id, name, description, created_at`

	var category models.Category
	err := s.db.QueryRow(query, req.Name, req.Description).
		Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return &category, nil
}

func (s *CategoryService) GetCategories() ([]models.Category, error) {
	query := `SELECT id, name, description, created_at FROM categories ORDER BY name`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		categories = append(categories, category)
	}

	return categories, nil
}

func (s *CategoryService) GetCategoryByID(id int) (*models.Category, error) {
	query := `SELECT id, name, description, created_at FROM categories WHERE id = $1`
	
	var category models.Category
	err := s.db.QueryRow(query, id).Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("category not found")
		}
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	return &category, nil
}

func (s *CategoryService) UpdateCategory(id int, req models.CategoryUpdateRequest) (*models.Category, error) {
	query := `
		UPDATE categories 
		SET name = $1, description = $2
		WHERE id = $3
		RETURNING id, name, description, created_at`

	var category models.Category
	err := s.db.QueryRow(query, req.Name, req.Description, id).
		Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("category not found")
		}
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	return &category, nil
}

func (s *CategoryService) DeleteCategory(id int) error {
	_, err := s.db.Exec("DELETE FROM categories WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}
	return nil
}
