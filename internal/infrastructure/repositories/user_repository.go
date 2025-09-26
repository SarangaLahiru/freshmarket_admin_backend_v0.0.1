package repositories

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"

	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetAll(orgID string, page, limit int) ([]*entities.User, int64, error) {
	var users []*entities.User
	var total int64

	offset := (page - 1) * limit

	// Count total
	if err := r.db.Model(&entities.User{}).Where("organization_id = ?", orgID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get users with pagination
	err := r.db.Where("organization_id = ?", orgID).
		Offset(offset).Limit(limit).
		Find(&users).Error

	return users, total, err
}

func (r *userRepository) GetByID(id string, orgID string) (*entities.User, error) {
	var user entities.User
	err := r.db.Where("id = ? AND organization_id = ?", id, orgID).First(&user).Error
	return &user, err
}

func (r *userRepository) Create(user *entities.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) Update(user *entities.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) Delete(id string, orgID string) error {
	return r.db.Where("id = ? AND organization_id = ?", id, orgID).Delete(&entities.User{}).Error
}