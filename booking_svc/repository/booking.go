package repository

import (
	"database/sql"
	"encoding/json"
	"log"

	"github.com/disharoy-08/booking_svc/models"
	_ "github.com/lib/pq"
)

type BookingRepository interface {
	Create(b *models.Booking) error
	List() ([]models.Booking, error)
	UpdateStatusFromEvent(msg []byte)
}

type bookingRepo struct {
	db *sql.DB
}

func InitDB() (*sql.DB, error) {
	conn := "postgres://user:password@db:5432/ride_db?sslmode=disable"
	return sql.Open("postgres", conn)
}

func NewBookingRepository(db *sql.DB) BookingRepository {
	return &bookingRepo{db: db}
}

func (r *bookingRepo) Create(b *models.Booking) error {
	_, err := r.db.Exec(
		"INSERT INTO bookings (id, pickup_lat, pickup_lng, drop_lat, drop_lng, price, status, driver_id, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)",
		b.ID, b.PickupLoc.Lat, b.PickupLoc.Lng, b.Dropoff.Lat, b.Dropoff.Lng, b.Price, b.Status, b.DriverID, b.CreatedAt,
	)
	return err
}

func (r *bookingRepo) List() ([]models.Booking, error) {
	rows, err := r.db.Query("SELECT id, price, status, driver_id FROM bookings ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking
	for rows.Next() {
		var b models.Booking
		rows.Scan(&b.ID, &b.Price, &b.Status, &b.DriverID)
		bookings = append(bookings, b)
	}
	return bookings, nil
}

func (r *bookingRepo) UpdateStatusFromEvent(msg []byte) {
	var event struct {
		BookingID string `json:"booking_id"`
		DriverID  string `json:"driver_id"`
		Status    string `json:"ride_status"`
	}
	if err := json.Unmarshal(msg, &event); err != nil {
		log.Println("Invalid event:", err)
		return
	}
	_, err := r.db.Exec("UPDATE bookings SET status=$1, driver_id=$2 WHERE id=$3", event.Status, event.DriverID, event.BookingID)
	if err != nil {
		log.Println("DB update error:", err)
	}
}
