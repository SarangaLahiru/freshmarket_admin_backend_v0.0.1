package services

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"
	"strings"
)

type ProductService struct {
	repo repositories.ProductRepository
}

func NewProductService(repo repositories.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) GetAll(orgID string, page, limit int, categoryID, search string) ([]*entities.Product, int64, error) {
	return s.repo.GetAll(orgID, page, limit, categoryID, search)
}

func (s *ProductService) GetByID(id, orgID string) (*entities.Product, error) {
	return s.repo.GetByID(id, orgID)
}

func (s *ProductService) Create(product *entities.Product) error {
	// Generate slug from name
	product.Slug = strings.ToLower(strings.ReplaceAll(product.Name, " ", "-"))
	product.InStock = product.StockCount > 0
	return s.repo.Create(product)
}

func (s *ProductService) Update(product *entities.Product) error {
	// Update slug if name changed
	if product.Name != "" {
		product.Slug = strings.ToLower(strings.ReplaceAll(product.Name, " ", "-"))
	}
	if product.StockCount >= 0 {
		product.InStock = product.StockCount > 0
	}
	return s.repo.Update(product)
}

func (s *ProductService) Delete(id, orgID string) error {
	return s.repo.Delete(id, orgID)
}

func (s *ProductService) GetFeatured(orgID string, limit int) ([]*entities.Product, error) {
	return s.repo.GetFeatured(orgID, limit)
}