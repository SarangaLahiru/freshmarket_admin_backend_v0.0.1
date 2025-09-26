package services

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"
)

type BannerService struct {
	repo repositories.BannerRepository
}

func NewBannerService(repo repositories.BannerRepository) *BannerService {
	return &BannerService{repo: repo}
}

func (s *BannerService) GetAll(orgID string) ([]*entities.Banner, error) {
	return s.repo.GetAll(orgID)
}

func (s *BannerService) GetByID(id, orgID string) (*entities.Banner, error) {
	return s.repo.GetByID(id, orgID)
}

func (s *BannerService) Create(banner *entities.Banner) error {
	return s.repo.Create(banner)
}

func (s *BannerService) Update(banner *entities.Banner) error {
	return s.repo.Update(banner)
}

func (s *BannerService) Delete(id, orgID string) error {
	return s.repo.Delete(id, orgID)
}

func (s *BannerService) GetActive(orgID string) ([]*entities.Banner, error) {
	return s.repo.GetActive(orgID)
}