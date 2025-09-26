package repositories

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"

	"gorm.io/gorm"
)

type organizationRepository struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) repositories.OrganizationRepository {
	return &organizationRepository{db: db}
}

func (r *organizationRepository) GetByID(id string) (*entities.Organization, error) {
	var org entities.Organization
	err := r.db.Where("id = ? AND is_active = ?", id, true).First(&org).Error
	return &org, err
}

func (r *organizationRepository) GetBySlug(slug string) (*entities.Organization, error) {
	var org entities.Organization
	err := r.db.Where("slug = ? AND is_active = ?", slug, true).First(&org).Error
	return &org, err
}

func (r *organizationRepository) Create(org *entities.Organization) error {
	return r.db.Create(org).Error
}

func (r *organizationRepository) Update(org *entities.Organization) error {
	return r.db.Save(org).Error
}