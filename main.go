package main

import (
	"fmt"
	"log"
	"seleksi_360/internal/configs"
	vehicleHandler "seleksi_360/internal/handler/vehicle"
	vehicleRepository "seleksi_360/internal/repository/vehicle"
	vehicleService "seleksi_360/internal/service/vehicle"
	"seleksi_360/pkg/database"
	"seleksi_360/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	// Define a new Gin router
	r := gin.Default()

	// Initialize the configuration
	var cfg *configs.Config
	
	err := configs.Init(
		configs.WithConfigFolder([]string{"./internal/configs"}),
		configs.WithConfigFile("config"),
		configs.WithConfigType("yaml"),
	)
	if err != nil {
		log.Fatalf("Error init config : %v", err)
	}

	// Get the configuration
	cfg = configs.GetConfig()

	// Initialize the logger
	 err = logger.InitLogger(cfg.Enviroment.Mode);

	if err != nil {
		fmt.Println("Failed to init logger:", err)
		return
	}

	// Connect to the database
	db, err := database.ConnectDB(cfg.Database.Database)

	if err != nil {
		log.Fatalf("Error connect database : %v", err)
	}

	// Set up middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Set up routes
	vehicleRps := vehicleRepository.NewVehicleRespository(db)
	// Set up services
	vehicleSvc := vehicleService.NewVehicleService(cfg, vehicleRps)
	// Set up handlers
	vehicleHandler := vehicleHandler.NewVehicleHandler(r, vehicleSvc)

	// Set up routes
	vehicleHandler.VehicleRouter()

	// Run the server
	r.Run(cfg.Service.Port)

}
