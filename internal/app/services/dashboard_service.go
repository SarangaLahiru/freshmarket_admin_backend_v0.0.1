package services

import (
	"freshmarket-backend/internal/domain/repositories"
)

type DashboardService struct {
	repo repositories.DashboardRepository
}

func NewDashboardService(repo repositories.DashboardRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

func (s *DashboardService) GetStats(orgID string) (*repositories.DashboardStats, error) {
	return s.repo.GetStats(orgID)
}

func (s *DashboardService) GetCustomerEngagement(orgID string) (*repositories.CustomerEngagement, error) {
	return s.repo.GetCustomerEngagement(orgID)
}

func (s *DashboardService) GetProductAnalytics(orgID string) (*repositories.ProductAnalytics, error) {
	return s.repo.GetProductAnalytics(orgID)
}

func (s *DashboardService) GetCustomerAnalytics(orgID string) (*repositories.CustomerAnalytics, error) {
	return s.repo.GetCustomerAnalytics(orgID)
}