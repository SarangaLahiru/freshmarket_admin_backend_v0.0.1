package repositories

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"

	"gorm.io/gorm"
)

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) repositories.CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) GetAll(orgID string) ([]*entities.Category, error) {
	var categories []*entities.Category
	err := r.db.Where("organization_id = ? AND is_active = ?", orgID, true).
		Order("name").
		Find(&categories).Error
	return categories, err
}

func (r *categoryRepository) GetByID(id string, orgID string) (*entities.Category, error) {
	var category entities.Category
	err := r.db.Where("id = ? AND organization_id = ?", id, orgID).First(&category).Error
	return &category, err
}

func (r *categoryRepository) Create(category *entities.Category) error {
	return r.db.Create(category).Error
}

func (r *categoryRepository) Update(category *entities.Category) error {
	return r.db.Save(category).Error
}

func (r *categoryRepository) Delete(id string, orgID string) error {
	return r.db.Where("id = ? AND organization_id = ?", id, orgID).Delete(&entities.Category{}).Error
}