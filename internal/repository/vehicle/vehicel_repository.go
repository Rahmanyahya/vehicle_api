package vehicle

import (
	"context"
	"database/sql"
	"seleksi_360/internal/model/vehicle"
)

func (r *repository) CreateVehicle(ctx context.Context, vehicle *vehicle.VehicleModel) error {
	query := "INSERT INTO vehicle (brand, model, year, price, created_at, updated_at) VALUES ($1, $2, $3, $4, NOW(), NOW())"

	_, err := r.db.ExecContext(ctx, query, vehicle.Brand, vehicle.Model, vehicle.Year, vehicle.Price)

	if err != nil {
		return err
	}

	return nil
}

func (r *repository) UpdateVehicle(ctx context.Context, vehicle *vehicle.VehicleModel) (*vehicle.VehicleModel, error) {
	query := "UPDATE vehicle SET brand = $1, model = $2, year = $3, price = $4, updated_at = NOW() WHERE id = $5 RETURNING id, brand, model, year, price, created_at, updated_at"

	row := r.db.QueryRowContext(ctx, query, vehicle.Brand, vehicle.Model, vehicle.Year, vehicle.Price, vehicle.ID)

	// TODO: Scan the returned row into the vehicle struct
	err := row.Scan(&vehicle.ID, &vehicle.Brand, &vehicle.Model, &vehicle.Year, &vehicle.Price, &vehicle.CreatedAt, &vehicle.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return vehicle, nil
}

func (r *repository) GetVehicleById(ctx context.Context, id uint) (*vehicle.VehicleModel, error) {
	query := "SELECT id, brand, model, year, price, created_at, updated_at FROM vehicle WHERE id = $1"

	row := r.db.QueryRowContext(ctx, query, id)

	vehicle := &vehicle.VehicleModel{}

	// TODO: Scan the returned row into the vehicle struct
	err := row.Scan(&vehicle.ID, &vehicle.Brand, &vehicle.Model, &vehicle.Year, &vehicle.Price, &vehicle.CreatedAt, &vehicle.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return vehicle, nil
}

func (r *repository) GetVehicle(ctx context.Context, brand, search string) ([]*vehicle.VehicleResponse, error) {
	query := "SELECT id, brand, model, year, price, created_at, updated_at FROM vehicle WHERE brand = $1 OR model LIKE $2"

	rows, err := r.db.QueryContext(ctx, query, brand, "%"+search+"%")

	if err != nil {
		return nil, err
	}

	var vehicles []*vehicle.VehicleResponse

	// TODO: Scan the returned rows into the vehicle struct
	for rows.Next() {
		vehicleData := &vehicle.VehicleModel{}
		err := rows.Scan(&vehicleData.ID, &vehicleData.Brand, &vehicleData.Model, &vehicleData.Year, &vehicleData.Price, &vehicleData.CreatedAt, &vehicleData.UpdatedAt)

		if err != nil {
			return nil, err
		}

		vehicle := &vehicle.VehicleResponse{ID: vehicleData.ID, Brand: vehicleData.Brand, Model: vehicleData.Model, Year: vehicleData.Year, Price: vehicleData.Price}

		vehicles = append(vehicles, vehicle)
	}

	return vehicles, nil
}

func (r *repository) DeleteVehicle(ctx context.Context, id uint) error {
	query := "DELETE FROM vehicle WHERE id = $1"

	_, err := r.db.ExecContext(ctx, query, id)

	if err != nil {
		return err
	}

	return nil
}
