package repositories

import (
	"freshmarket-backend/internal/domain/entities"
)

type ProductRepository interface {
	GetAll(orgID string, page, limit int, categoryID, search string) ([]*entities.Product, int64, error)
	GetByID(id string, orgID string) (*entities.Product, error)
	Create(product *entities.Product) error
	Update(product *entities.Product) error
	Delete(id string, orgID string) error
	GetFeatured(orgID string, limit int) ([]*entities.Product, error)
}