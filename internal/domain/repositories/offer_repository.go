package repositories

import (
	"freshmarket-backend/internal/domain/entities"
)

type OfferRepository interface {
	GetAll(orgID string) ([]*entities.Offer, error)
	GetByID(id string, orgID string) (*entities.Offer, error)
	Create(offer *entities.Offer) error
	Update(offer *entities.Offer) error
	Delete(id string, orgID string) error
	GetActive(orgID string) ([]*entities.Offer, error)
}