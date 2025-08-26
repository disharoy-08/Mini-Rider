// package main

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// )

// func main() {
// 	r := gin.Default()
// 	r.GET("/bookings", func(c *gin.Context) {
// 		c.JSON(http.StatusOK, gin.H{"bookings": []string{"Alice", "Bob"}})
// 	})
// 	r.Run(":8082")
// }

package main

import (
	"log"
	"net/http"

	"github.com/disharoy-08/booking_svc/handlers"
	"github.com/disharoy-08/booking_svc/mq"
	"github.com/disharoy-08/booking_svc/repository"
	"github.com/disharoy-08/booking_svc/service"
	"github.com/gin-gonic/gin"
)

func main() {
	// DB setup (simplified)
	db, err := repository.InitDB()
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	// MQ setup
	rmq, err := mq.NewRabbitMQ()
	if err != nil {
		log.Fatal("RabbitMQ connection failed:", err)
	}
	defer rmq.Close()

	// Repos + Services
	bookingRepo := repository.NewBookingRepository(db)
	bookingSvc := service.NewBookingService(bookingRepo, rmq)

	// Start consumer (listen booking.accepted)
	go bookingSvc.StartBookingAcceptedConsumer()

	// HTTP routes
	r := gin.Default()
	r.POST("/bookings", handlers.CreateBookingHandler(bookingSvc))
	r.GET("/bookings", handlers.ListBookingsHandler(bookingSvc))

	log.Println("Booking service running on :8080")
	http.ListenAndServe(":8080", r)
}
