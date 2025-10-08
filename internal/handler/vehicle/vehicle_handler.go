package vehicle

import (
	"net/http"
	"seleksi_360/internal/helper"
	"seleksi_360/internal/model/vehicle"
	"seleksi_360/internal/model/web"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateVehicle(c *gin.Context) {
	ctx := c.Request.Context()

	var req vehicle.VehicleRequest

	// TODO: Validate User Input Using Binding
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		validationError := helper.ParseValidationError(err)
		c.JSON(400, gin.H{"error": validationError})
		return
	}

	// TODO: Create Vehicle
	err := h.service.CreateVehicle(ctx, &req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, web.WebResponse{
		Message:   "success create vehicle",
		Success: true,
		Data:    nil,
	})
}

func (h *Handler) UpdateVehicle(c *gin.Context) {
	ctx := c.Request.Context()

	// TODO: Get vehicle by id
	idPrams := c.Param("id")
	id, err := strconv.Atoi(idPrams)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	dataVehicle, err := h.service.GetVehicleById(ctx, uint(id))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if dataVehicle == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "vehicle not found",
		})
		return
	}

	// TODO: Validate User Input
	var req vehicle.VehicleRequestUpdate
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		validationError := helper.ParseValidationError(err)
		c.JSON(400, gin.H{"error": validationError})
		return
	}

	dataVehicle.Brand = req.Brand
	dataVehicle.Model = req.Model
	dataVehicle.Year = req.Year
	dataVehicle.Price = req.Price

	// TODO: Call service to update vehicle
	vehicleData, err := h.service.UpdateVehicle(ctx, uint(id), dataVehicle)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	response := vehicle.VehicleResponse{
		ID:    vehicleData.ID,
		Brand: vehicleData.Brand,
		Model: vehicleData.Model,
		Year:  vehicleData.Year,
		Price: vehicleData.Price,
	}

	c.JSON(http.StatusOK, web.WebResponse{
		Message: "success update vehicle",
		Success: true,
		Data:   response,
	})
}

func (h *Handler) GetVehicle(c *gin.Context) {
	ctx := c.Request.Context()
	brand := c.Query("brand")
	search := c.Query("search")

	vehicleData, err := h.service.GetVehicle(ctx, brand, search)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, web.WebResponse{
		Message: "success get vehicle",
		Success: true,
		Data:   vehicleData,
	})
}

func (h *Handler) GetVehicleById(c *gin.Context) {
	ctx := c.Request.Context()

	// TODO: Get vehicle by id
	idPrams := c.Param("id")
	id, err := strconv.Atoi(idPrams)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// TODO: Call service to get vehicle by id
	vehicleData, err := h.service.GetVehicleById(ctx, uint(id))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if vehicleData == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "vehicle not found",
		})
		return
	}

	response := vehicle.VehicleResponse{
		ID:    vehicleData.ID,
		Brand: vehicleData.Brand,
		Model: vehicleData.Model,
		Year:  vehicleData.Year,
		Price: vehicleData.Price,
	}

	c.JSON(http.StatusOK, web.WebResponse{
		Message: "success get vehicle by id",
		Success: true,
		Data:  response,
	})
}

func (h *Handler) DeleteVehicle(c *gin.Context) {
	ctx := c.Request.Context()
	idPrams := c.Param("id")
	id, err := strconv.Atoi(idPrams)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// TODO: Get vehicle by id
	vehicleData, err := h.service.GetVehicleById(ctx, uint(id))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if vehicleData == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "vehicle not found",
		})
		return
	}

	err = h.service.DeleteVehicle(ctx, uint(id))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success delete vehicle",
		"status":  true,
		"data":    nil,
	})
}
