# Vehicle CRUD API - SELEKSI 360

REST API untuk mengelola data kendaraan (Vehicle) dengan operasi CRUD lengkap menggunakan Golang, Gin Framework, dan PostgreSQL.

## 📋 Tech Stack

- **Golang** - Programming Language
- **Gin** - HTTP Web Framework
- **PostgreSQL** - Database
- **golang-migrate** - Database Migration
- **Docker & Docker Compose** - Containerization

## 🚀 Cara Menjalankan Project

### Menggunakan Docker Compose (Recommended)

```bash
# Clone repository
git clone <repository-url>
cd SELEKSI_360

# Jalankan dengan docker compose
docker-compose up -d

# API akan berjalan di http://localhost:8080
```

### Manual (Tanpa Docker)

```bash
# 1. Install dependencies
go mod download

# 2. Setup database PostgreSQL
# Buat database dengan nama: vehicle_db

# 3. Jalankan migration
migrate -path db/migrations -database "postgresql://user:password@localhost:5432/vehicle_db?sslmode=disable" up

# 4. Set environment variables (optional)
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=your_password
export DB_NAME=vehicle_db
export APP_PORT=8080

# 5. Jalankan aplikasi
go run main.go

# API akan berjalan di http://localhost:8080
```

## 📁 Struktur Folder

```
vehicle_api/
├── db/
│   └── migrations/              # Database migration files
│       ├── 000001_add_table_vehicle.down.sql
│       └── 000001_add_table_vehicle.up.sql
├── docs/
│   └── vehicle_spec.md         # API Specification
├── configs/
│   ├── config.go               # Configuration loader
│   ├── config.yaml             # Configuration file
│   └── types.go                # Configuration types
├── handler/
│   └── vehicle/
│       ├── handler.go          # HTTP handlers
│       └── vehicle_handler.go  # Vehicle-specific handlers
├── helper/                     # Helper functions & utilities
├── model/
│   ├── vehicle/
│   │   ├── vehicle_models.go   # Vehicle entity & DTOs
│   │   └── web/                # Web response models
├── repository/
│   └── vehicle/
│       ├── repository.go       # Repository interface
│       └── vehicle_repository.go # Vehicle repository implementation
├── service/
│   └── vehicle/
│       ├── service.go          # Service interface
│       └── vehicle_service.go  # Vehicle service implementation
├── test/                       # E2E tests
├── pkg/
│   └── database/
│       └── sql.go              # Database connection
├── main.go                     # Application entry point
├── go.mod                      # Go module dependencies
├── go.sum                      # Go module checksums
├── Makefile                    # Build automation
├── docker-compose.yml          # Docker compose configuration
└── README.md                   # Project documentation
```

## 🧪 Testing

### Menjalankan E2E Tests

```bash
# Pastikan API sudah running
go run main.go

# Di terminal lain, jalankan test
go test -v ./test

# Atau dengan coverage
go test -v -cover ./test
```

### Test Coverage

- ✅ Create Vehicle (Success & Validation Failed)
- ✅ Get All Vehicles
- ✅ Get Vehicle by ID (Success & Not Found)
- ✅ Update Vehicle (Success, Not Found & Validation Failed)
- ✅ Delete Vehicle (Success & Not Found)

**Total: 18 test cases**

---

## 📈 Future Planing Logging

Menggunakan Otel (Open Telementory) untuk memudahkan dalam debugging dan performance monitoring kedepannya

## 📝 Postman Collection

Import file `Vehicle Crud - 360.postman_collection.json` ke Postman untuk testing API atau kamu dapat melihat dokumentasi di docs.

---

## 🗄️ Database Schema

```sql
CREATE TABLE vehicles (
    id SERIAL PRIMARY KEY,
    brand VARCHAR(100) NOT NULL,
    model VARCHAR(100) NOT NULL,
    year INTEGER NOT NULL,
    price DECIMAL(15,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```
---

## 🛠️ Development Commands

```bash
# Install dependencies
go mod download

# Tidy dependencies
go mod tidy

# Run application
go run main.go

# Build binary
go build -o bin/app main.go

# Run tests
go test -v ./...

# Run with hot reload (using air)
air

# Database migration up
make migrate-up

# Database migration down
make migrate-down

# Create new migration
make migrate-create name="migration_name"
```

---

## 📦 Dependencies

```go
require (
    github.com/gin-gonic/gin
    github.com/lib/pg
    github.com/stretchr/testify 
    github.com/spf13/viper 
    github.com/go-playground/validator/v10
    go.uber.org/zap
)
```

---

## 🔐 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `vehicle_db` |
| `APP_PORT` | Application port | `8080` |

---

## 📄 License

MIT License

---

## 👨‍💻 Author

**Yahya Az Zyahabby Rahman | rahmanyahya647@gmail.com**

---

## 🤝 Contributing

1. Fork the project
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

---

## 📞 Support

Untuk pertanyaan atau issue, silakan buka issue di repository GitHub.