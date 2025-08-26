package service

import (
	"github.com/disharoy-08/driver_svc/models"
	"github.com/disharoy-08/driver_svc/repository"
)

type DriverService struct {
	repo *repository.DriverRepository
}

func NewDriverService(repo *repository.DriverRepository) *DriverService {
	return &DriverService{repo: repo}
}

func (s *DriverService) GetDrivers() []models.Driver {
	return s.repo.FindAll()
}
