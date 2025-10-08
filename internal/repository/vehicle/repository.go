package vehicle

import "database/sql"

type repository struct {
	db *sql.DB
}

func NewVehicleRespository(db *sql.DB) *repository {
	return &repository{
		db: db,
	}
}