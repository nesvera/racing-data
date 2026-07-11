package device

import (
	"context"
)

type Service struct {
	repo *Repository
}

type CreateDeviceInput struct {
	Name       string
	ExternalId string
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateDevice(ctx context.Context, input CreateDeviceInput) (Device, error) {
	device := Device{Name: input.Name, ExternalId: input.ExternalId}
	return s.repo.CreateDeviceDb(ctx, device)
}

func (s *Service) ListDevices(ctx context.Context) ([]Device, error) {
	return s.repo.ListDevicesDb(ctx)
}

func (s *Service) GetDevice(ctx context.Context, id string) (Device, error) {
	return s.repo.GetDeviceDb(ctx, id)
}
