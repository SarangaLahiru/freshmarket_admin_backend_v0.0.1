package repositories

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"
	"time"

	"gorm.io/gorm"
)

type offerRepository struct {
	db *gorm.DB
}

func NewOfferRepository(db *gorm.DB) repositories.OfferRepository {
	return &offerRepository{db: db}
}

func (r *offerRepository) GetAll(orgID string) ([]*entities.Offer, error) {
	var offers []*entities.Offer
	err := r.db.Where("organization_id = ?", orgID).
		Order("created_at DESC").
		Find(&offers).Error
	return offers, err
}

func (r *offerRepository) GetByID(id string, orgID string) (*entities.Offer, error) {
	var offer entities.Offer
	err := r.db.Where("id = ? AND organization_id = ?", id, orgID).First(&offer).Error
	return &offer, err
}

func (r *offerRepository) Create(offer *entities.Offer) error {
	return r.db.Create(offer).Error
}

func (r *offerRepository) Update(offer *entities.Offer) error {
	return r.db.Save(offer).Error
}

func (r *offerRepository) Delete(id string, orgID string) error {
	return r.db.Where("id = ? AND organization_id = ?", id, orgID).Delete(&entities.Offer{}).Error
}

func (r *offerRepository) GetActive(orgID string) ([]*entities.Offer, error) {
	var offers []*entities.Offer
	err := r.db.Where("organization_id = ? AND is_active = ? AND valid_until > ?", orgID, true, time.Now()).
		Order("created_at DESC").
		Find(&offers).Error
	return offers, err
}