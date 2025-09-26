package repositories

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"

	"gorm.io/gorm"
)

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) repositories.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) GetAll(orgID string, page, limit int, categoryID, search string) ([]*entities.Product, int64, error) {
	var products []*entities.Product
	var total int64

	offset := (page - 1) * limit
	query := r.db.Model(&entities.Product{}).Where("organization_id = ? AND is_active = ?", orgID, true)

	if categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	if search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get products with pagination and preload category
	err := query.Preload("Category").
		Offset(offset).Limit(limit).
		Find(&products).Error

	return products, total, err
}

func (r *productRepository) GetByID(id string, orgID string) (*entities.Product, error) {
	var product entities.Product
	err := r.db.Preload("Category").Preload("Images").Preload("Tags").
		Where("id = ? AND organization_id = ?", id, orgID).
		First(&product).Error
	return &product, err
}

func (r *productRepository) Create(product *entities.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) Update(product *entities.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id string, orgID string) error {
	return r.db.Where("id = ? AND organization_id = ?", id, orgID).Delete(&entities.Product{}).Error
}

func (r *productRepository) GetFeatured(orgID string, limit int) ([]*entities.Product, error) {
	var products []*entities.Product
	err := r.db.Preload("Category").
		Where("organization_id = ? AND is_featured = ? AND is_active = ?", orgID, true, true).
		Limit(limit).
		Find(&products).Error
	return products, err
}