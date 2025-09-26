package repositories

import (
	"freshmarket-backend/internal/domain/entities"
	domainrepo "freshmarket-backend/internal/domain/repositories" // 👈 alias to avoid name shadowing

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type authRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) domainrepo.AuthRepository {
	return &authRepository{db: db}
}

// Interface expects (email string, orgID string) -> keep as-is
func (r *authRepository) FindUserByEmail(email string, orgID string) (*entities.User, error) {
	var user entities.User

	q := r.db.Where("email = ?", email)
	// If orgID is provided, constrain by org (or global users with NULL org)
	if orgID != "" {
		q = q.Where("(organization_id = ? OR organization_id IS NULL)", orgID)
	}

	if err := q.First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// 👇 Align to interface: (userID uuid.UUID, orgID string)
func (r *authRepository) FindUserWithRoles(userID uuid.UUID, orgID string) (*entities.User, error) {
	var user entities.User

	q := r.db.Preload("UserRoles.Role").Preload("Organization").
		Where("id = ?", userID)

	if orgID != "" {
		q = q.Where("(organization_id = ? OR organization_id IS NULL)", orgID)
	}

	if err := q.First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
func (r *authRepository) FindUserByEmailAnyOrg(email string) (*entities.User, error) {
	var user entities.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// 👇 Align to interface: (userID uuid.UUID, orgID string)
func (r *authRepository) GetUserPermissions(userID uuid.UUID, orgID string) ([]string, error) {
	// TODO: Replace with real query from your ACL tables
	return []string{
		"products:view", "products:create", "products:update", "products:delete",
		"users:view", "users:create", "users:update", "users:delete",
		"offers:view", "offers:create", "offers:update", "offers:delete",
		"banners:view", "banners:create", "banners:update", "banners:delete",
		"analytics:view", "analytics:export", "org:settings",
	}, nil
}

func (r *authRepository) CreateUser(user *entities.User) error {
	return r.db.Create(user).Error
}

func (r *authRepository) UpdateUser(user *entities.User) error {
	return r.db.Save(user).Error
}
