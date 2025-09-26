package repositories

import (
	"freshmarket-backend/internal/domain/entities"
)

type UserRepository interface {
	GetAll(orgID string, page, limit int) ([]*entities.User, int64, error)
	GetByID(id string, orgID string) (*entities.User, error)
	Create(user *entities.User) error
	Update(user *entities.User) error
	Delete(id string, orgID string) error
}