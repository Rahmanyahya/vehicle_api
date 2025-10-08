package vehicle

import (
	"context"
	"seleksi_360/internal/model/vehicle"

	"github.com/gin-gonic/gin"
)

// Define interface
type vehicleService interface {
	CreateVehicle(ctx context.Context, req *vehicle.VehicleRequest) error
	GetVehicle(ctx context.Context, brand, search string) ([]*vehicle.VehicleResponse, error)
	GetVehicleById(ctx context.Context, id uint) (*vehicle.VehicleModel, error)
	UpdateVehicle(ctx context.Context, id uint, req *vehicle.VehicleModel) (*vehicle.VehicleModel, error)
	DeleteVehicle(ctx context.Context, id uint) error
}

// Define struct Handler
type Handler struct {
	*gin.Engine
	service vehicleService
}

// Define NewVehicleHandler
func NewVehicleHandler(gin *gin.Engine, service vehicleService) *Handler {
	return &Handler{Engine: gin, service: service}
}

// Define VehicleRouter
func (h *Handler) VehicleRouter() {
	router := h.Group("vehicles")

	// Define routes and call handler for vehicle

	// TODO: Create vehicle Router
	router.POST("/", h.CreateVehicle)

	// TODO: Get vehicle Router (Many)
	router.GET("/", h.GetVehicle)

	// TODO: Get vehicle Router (One)
	router.GET("/:id", h.GetVehicleById)

	// TODO: Update vehicle Router
	router.PUT("/:id", h.UpdateVehicle)

	// TODO: Delete vehicle Router
	router.DELETE("/:id", h.DeleteVehicle)
}
