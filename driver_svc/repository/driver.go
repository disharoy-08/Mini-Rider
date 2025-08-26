package repository

import (
	"github.com/disharoy-08/driver_svc/models"
)

type DriverRepository struct {
	drivers []models.Driver
}

func NewDriverRepository() *DriverRepository {
	return &DriverRepository{
		drivers: []models.Driver{
			{ID: "d1", Name: "John", Email: "john@example.com"},
			{ID: "d2", Name: "Mike", Email: "mike@example.com"},
		},
	}
}

func (r *DriverRepository) FindAll() []models.Driver {
	return r.drivers
}
