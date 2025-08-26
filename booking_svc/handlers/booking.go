package handlers

import (
	"net/http"

	"github.com/disharoy-08/booking_svc/service"
	"github.com/gin-gonic/gin"
)

func CreateBookingHandler(svc *service.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req service.CreateBookingRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		booking, err := svc.CreateBooking(req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, booking)
	}
}

func ListBookingsHandler(svc *service.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		bookings, err := svc.ListBookings()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, bookings)
	}
}
