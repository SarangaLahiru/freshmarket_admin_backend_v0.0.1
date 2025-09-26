package repositories

import (
	"freshmarket-backend/internal/domain/entities"
)

type OrganizationRepository interface {
	GetByID(id string) (*entities.Organization, error)
	GetBySlug(slug string) (*entities.Organization, error)
	Create(org *entities.Organization) error
	Update(org *entities.Organization) error
}