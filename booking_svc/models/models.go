package models

import "time"

type Location struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Booking struct {
	ID        string    `json:"booking_id"`
	PickupLoc Location  `json:"pickuploc"`
	Dropoff   Location  `json:"dropoff"`
	Price     float64   `json:"price"`
	Status    string    `json:"ride_status"`
	DriverID  *string   `json:"driver_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
