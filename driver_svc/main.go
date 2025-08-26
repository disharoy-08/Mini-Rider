// package main

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// )

// func main() {
// 	r := gin.Default()
// 	r.GET("/drivers", func(c *gin.Context) {
// 		c.JSON(http.StatusOK, gin.H{"drivers": []string{"John", "Mike"}})
// 	})
// 	r.Run(":8081")
// }

package main

import (
	"github.com/disharoy-08/driver_svc/handlers"
	"github.com/disharoy-08/driver_svc/repository"
	"github.com/disharoy-08/driver_svc/service"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// setup repository + service + handler
	repo := repository.NewDriverRepository()
	svc := service.NewDriverService(repo)
	handler := handlers.NewDriverHandler(svc)

	// routes
	r.GET("/drivers", handler.GetDrivers)

	r.Run(":8082")
}
