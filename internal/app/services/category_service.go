package services

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"
	"strings"
)

type CategoryService struct {
	repo repositories.CategoryRepository
}

func NewCategoryService(repo repositories.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) GetAll(orgID string) ([]*entities.Category, error) {
	return s.repo.GetAll(orgID)
}

func (s *CategoryService) GetByID(id, orgID string) (*entities.Category, error) {
	return s.repo.GetByID(id, orgID)
}

func (s *CategoryService) Create(category *entities.Category) error {
	// Generate slug from name
	category.Slug = strings.ToLower(strings.ReplaceAll(category.Name, " ", "-"))
	return s.repo.Create(category)
}

func (s *CategoryService) Update(category *entities.Category) error {
	// Update slug if name changed
	if category.Name != "" {
		category.Slug = strings.ToLower(strings.ReplaceAll(category.Name, " ", "-"))
	}
	return s.repo.Update(category)
}

func (s *CategoryService) Delete(id, orgID string) error {
	return s.repo.Delete(id, orgID)
}