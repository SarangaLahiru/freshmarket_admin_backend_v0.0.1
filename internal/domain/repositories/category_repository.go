package repositories

import (
	"freshmarket-backend/internal/domain/entities"
)

type CategoryRepository interface {
	GetAll(orgID string) ([]*entities.Category, error)
	GetByID(id string, orgID string) (*entities.Category, error)
	Create(category *entities.Category) error
	Update(category *entities.Category) error
	Delete(id string, orgID string) error
}