package services

import (
	"freshmarket-backend/internal/domain/entities"
	"freshmarket-backend/internal/domain/repositories"
)

type OfferService struct {
	repo repositories.OfferRepository
}

func NewOfferService(repo repositories.OfferRepository) *OfferService {
	return &OfferService{repo: repo}
}

func (s *OfferService) GetAll(orgID string) ([]*entities.Offer, error) {
	return s.repo.GetAll(orgID)
}

func (s *OfferService) GetByID(id, orgID string) (*entities.Offer, error) {
	return s.repo.GetByID(id, orgID)
}

func (s *OfferService) Create(offer *entities.Offer) error {
	return s.repo.Create(offer)
}

func (s *OfferService) Update(offer *entities.Offer) error {
	return s.repo.Update(offer)
}

func (s *OfferService) Delete(id, orgID string) error {
	return s.repo.Delete(id, orgID)
}

func (s *OfferService) GetActive(orgID string) ([]*entities.Offer, error) {
	return s.repo.GetActive(orgID)
}