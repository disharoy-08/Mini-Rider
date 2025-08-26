package service

import (
	"time"

	"github.com/disharoy-08/booking_svc/models"
	"github.com/disharoy-08/booking_svc/mq"
	"github.com/disharoy-08/booking_svc/repository"
	"github.com/google/uuid"
)

type BookingService struct {
	repo repository.BookingRepository
	mq   *mq.RabbitMQ
}

func NewBookingService(repo repository.BookingRepository, mq *mq.RabbitMQ) *BookingService {
	return &BookingService{repo: repo, mq: mq}
}

type CreateBookingRequest struct {
	PickupLoc models.Location `json:"pickuploc"`
	Dropoff   models.Location `json:"dropoff"`
	Price     float64         `json:"price"`
}

func (s *BookingService) CreateBooking(req CreateBookingRequest) (*models.Booking, error) {
	booking := &models.Booking{
		ID:        uuid.NewString(),
		PickupLoc: req.PickupLoc,
		Dropoff:   req.Dropoff,
		Price:     req.Price,
		Status:    "Requested",
		CreatedAt: time.Now(),
	}

	if err := s.repo.Create(booking); err != nil {
		return nil, err
	}

	// Publish booking.created
	s.mq.Publish("booking.created", booking)

	return booking, nil
}

func (s *BookingService) ListBookings() ([]models.Booking, error) {
	bookings, err := s.repo.List()
	if err != nil {
		return nil, err
	}
	return bookings, nil
}

func (s *BookingService) StartBookingAcceptedConsumer() {
	s.mq.Consume("booking.accepted", func(msg []byte) {
		s.repo.UpdateStatusFromEvent(msg)
	})
}
