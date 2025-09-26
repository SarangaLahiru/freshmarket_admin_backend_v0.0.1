package repositories

import (
	"freshmarket-backend/internal/domain/entities"

	"github.com/google/uuid"
)

type AuthRepository interface {
	FindUserByEmail(email string, orgID string) (*entities.User, error)
	FindUserWithRoles(userID uuid.UUID, orgID string) (*entities.User, error)
	FindUserByEmailAnyOrg(email string) (*entities.User, error)
	GetUserPermissions(userID uuid.UUID, orgID string) ([]string, error)
	CreateUser(user *entities.User) error
	UpdateUser(user *entities.User) error
}
