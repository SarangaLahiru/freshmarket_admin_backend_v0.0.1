package repositories

import (
	"freshmarket-backend/internal/domain/entities"
)

type BannerRepository interface {
	GetAll(orgID string) ([]*entities.Banner, error)
	GetByID(id string, orgID string) (*entities.Banner, error)
	Create(banner *entities.Banner) error
	Update(banner *entities.Banner) error
	Delete(id string, orgID string) error
	GetActive(orgID string) ([]*entities.Banner, error)
}