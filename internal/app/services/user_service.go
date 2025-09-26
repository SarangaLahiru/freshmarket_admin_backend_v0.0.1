package services

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"
)

type UserService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetAll(orgID string, page, limit int) ([]*entities.User, int64, error) {
	users, total, err := s.repo.GetAll(orgID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	// Remove password hashes before returning
	for _, user := range users {
		user.PasswordHash = ""
	}

	return users, total, err
}

func (s *UserService) GetByID(id, orgID string) (*entities.User, error) {
	user, err := s.repo.GetByID(id, orgID)
	if err != nil {
		return nil, err
	}

	user.PasswordHash = ""
	return user, nil
}

func (s *UserService) Create(user *entities.User) error {
	return s.repo.Create(user)
}

func (s *UserService) Update(user *entities.User) error {
	return s.repo.Update(user)
}

func (s *UserService) Delete(id, orgID string) error {
	return s.repo.Delete(id, orgID)
}