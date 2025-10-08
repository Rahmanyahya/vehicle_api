package vehicle

import "time"

// Vehicle Entity
type (
	VehicleModel struct {
		ID uint `db:"id"`
		Brand string `db:"brand"`
		Model string `db:"model"`
		Year int64 `db:"year"`
		Price float64 `db:"price"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}
)

// Vehicle Request
type (

	VehicleRequest struct {
		Brand string `json:"brand" binding:"required,min=5,max=100"`
		Model string `json:"model" binding:"required,min=5,max=100"`
		Year int64 `json:"year" binding:"required,gte=1900,lte=2025"`
		Price float64 `json:"price" binding:"required,gte=0"`
	}

	VehicleRequestUpdate struct {
		Brand string  `json:"brand" binding:"omitempty,min=5,max=100"`
		Model string  `json:"model" binding:"omitempty,min=5,max=100"`
		Year  int64   `json:"year"  binding:"omitempty,gte=1900,lte=2025"`
		Price float64 `json:"price" binding:"omitempty,gte=0"`
	}

)

// Vehicle Response
type (

	VehicleResponse struct {
		ID uint `json:"id"`
		Brand string `json:"brand"`
		Model string `json:"model"`
		Year int64 `json:"year"`
		Price float64 `json:"price"`
	}

)