package handlers

import (
	"net/http"

	"github.com/disharoy-08/driver_svc/service"
	"github.com/gin-gonic/gin"
)

type DriverHandler struct {
	svc *service.DriverService
}

func NewDriverHandler(svc *service.DriverService) *DriverHandler {
	return &DriverHandler{svc: svc}
}

func (h *DriverHandler) GetDrivers(c *gin.Context) {
	drivers := h.svc.GetDrivers()
	c.JSON(http.StatusOK, drivers)
}
