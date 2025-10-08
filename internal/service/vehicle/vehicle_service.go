package vehicle

import (
	"context"
	"seleksi_360/internal/model/vehicle"
	"seleksi_360/pkg/logger"
)

func (s *service) CreateVehicle(ctx context.Context, req *vehicle.VehicleRequest) error {
	const scopes = "service.vehicle.CreateVehicle"
	const contest = "Create Vehicle"

	logger.LogMessage(contest, scopes, "start create vehicle", "info")

	// Validate user input
	if err := s.validate.Struct(req); err != nil {
		logger.LogMessage(contest, scopes, "validation failed: "+err.Error(), "error")
		return err
	}

	v := &vehicle.VehicleModel{
		Brand: req.Brand,
		Model: req.Model,
		Year:  req.Year,
		Price: req.Price,
	}

	logger.LogMessage(contest, scopes, "input validated", "info")

	// Call repository to create vehicle
	if err := s.repository.CreateVehicle(ctx, v); err != nil {
		logger.LogMessage(contest, scopes, "failed to create vehicle: "+err.Error(), "error")
		return err
	}

	logger.LogMessage(contest, scopes, "vehicle created successfully", "info")
	return nil
}

func (s *service) UpdateVehicle(ctx context.Context, id uint, req *vehicle.VehicleModel) (*vehicle.VehicleModel, error) {
	const scopes = "service.vehicle.UpdateVehicle"
	const contest = "Update Vehicle"

	if err := s.validate.Struct(req); err != nil {
		logger.LogMessage(contest, scopes, "validation failed: "+err.Error(), "error")
		return nil, err
	}

	v := &vehicle.VehicleModel{
		ID:    id,
		Brand: req.Brand,
		Model: req.Model,
		Year:  req.Year,
		Price: req.Price,
	}

	updatedVehicle, err := s.repository.UpdateVehicle(ctx, v)
	if err != nil {
		logger.LogMessage(contest, scopes, "failed to update vehicle: "+err.Error(), "error")
		return nil, err
	}

	logger.LogMessage(contest, scopes, "vehicle updated successfully", "info")
	return updatedVehicle, nil
}

func (s *service) GetVehicle(ctx context.Context, brand, search string) ([]*vehicle.VehicleResponse, error) {
	const scopes = "service.vehicle.GetVehicle"
	const contest = "Get Vehicle"

	data, err := s.repository.GetVehicle(ctx, brand, search)
	if err != nil {
		logger.LogMessage(contest, scopes, "failed to get vehicles: "+err.Error(), "error")
		return nil, err
	}

	logger.LogMessage(contest, scopes, "vehicles retrieved successfully", "info")
	return data, nil
}

func (s *service) GetVehicleById(ctx context.Context, id uint) (*vehicle.VehicleModel, error) {
	const scopes = "service.vehicle.GetVehicleById"
	const contest = "Get Vehicle By ID"

	v, err := s.repository.GetVehicleById(ctx, id)
	if err != nil {
		logger.LogMessage(contest, scopes, "failed to get vehicle by id: "+err.Error(), "error")
		return nil, err
	}

	if v == nil {
		logger.LogMessage(contest, scopes, "vehicle not found", "warn")
		return nil, nil
	}

	logger.LogMessage(contest, scopes, "vehicle retrieved successfully", "info")
	return v, nil
}

func (s *service) DeleteVehicle(ctx context.Context, id uint) error {
	const scopes = "service.vehicle.DeleteVehicle"
	const contest = "Delete Vehicle"

	v, err := s.repository.GetVehicleById(ctx, id)
	if err != nil {
		logger.LogMessage(contest, scopes, "failed to get vehicle by id: "+err.Error(), "error")
		return err
	}

	if v == nil {
		logger.LogMessage(contest, scopes, "vehicle not found", "warn")
		return nil
	}

	if err := s.repository.DeleteVehicle(ctx, id); err != nil {
		logger.LogMessage(contest, scopes, "failed to delete vehicle: "+err.Error(), "error")
		return err
	}

	logger.LogMessage(contest, scopes, "vehicle deleted successfully", "info")
	return nil
}
