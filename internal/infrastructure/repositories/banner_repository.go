package repositories

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"

	"gorm.io/gorm"
)

type bannerRepository struct {
	db *gorm.DB
}

func NewBannerRepository(db *gorm.DB) repositories.BannerRepository {
	return &bannerRepository{db: db}
}

func (r *bannerRepository) GetAll(orgID string) ([]*entities.Banner, error) {
	var banners []*entities.Banner
	err := r.db.Where("organization_id = ?", orgID).
		Order("sort_order, created_at DESC").
		Find(&banners).Error
	return banners, err
}

func (r *bannerRepository) GetByID(id string, orgID string) (*entities.Banner, error) {
	var banner entities.Banner
	err := r.db.Where("id = ? AND organization_id = ?", id, orgID).First(&banner).Error
	return &banner, err
}

func (r *bannerRepository) Create(banner *entities.Banner) error {
	return r.db.Create(banner).Error
}

func (r *bannerRepository) Update(banner *entities.Banner) error {
	return r.db.Save(banner).Error
}

func (r *bannerRepository) Delete(id string, orgID string) error {
	return r.db.Where("id = ? AND organization_id = ?", id, orgID).Delete(&entities.Banner{}).Error
}

func (r *bannerRepository) GetActive(orgID string) ([]*entities.Banner, error) {
	var banners []*entities.Banner
	err := r.db.Where("organization_id = ? AND is_active = ?", orgID, true).
		Order("sort_order, created_at DESC").
		Find(&banners).Error
	return banners, err
}