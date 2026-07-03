package device

import (
	"context"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateDevice(ctx context.Context, device Device) (Device, error) {
	return s.repo.CreateDeviceDb(ctx, device)
}
