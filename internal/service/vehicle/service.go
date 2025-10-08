package vehicle

import (
	"context"
	"seleksi_360/internal/configs"
	"seleksi_360/internal/model/vehicle"

	"github.com/go-playground/validator/v10"
)

type VehicleRepository interface {
	CreateVehicle(ctx context.Context, vehicle *vehicle.VehicleModel) error
	UpdateVehicle(ctx context.Context, vehicle *vehicle.VehicleModel) (*vehicle.VehicleModel, error)
	GetVehicle(ctx context.Context, brand, search string) ([]*vehicle.VehicleResponse, error)
	GetVehicleById(ctx context.Context, id uint) (*vehicle.VehicleModel, error)
	DeleteVehicle(ctx context.Context, id uint) error
}

type service struct {
	cfg        *configs.Config
	repository VehicleRepository
	validate   *validator.Validate
}

func NewVehicleService(cfg *configs.Config, repository VehicleRepository) *service {
	return &service{cfg: cfg, repository: repository, validate: validator.New()}
}
