package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

const baseURL = "http://localhost:8080" 

type WebResponse struct {
	Message string      `json:"message"`
	Status  bool        `json:"status"`
	Data    interface{} `json:"data"`
}

type ErrorResponse struct {
	Error interface{} `json:"error"`
}

type VehicleResponse struct {
	ID    uint    `json:"id"`
	Brand string  `json:"brand"`
	Model string  `json:"model"`
	Year  int64   `json:"year"`
	Price float64 `json:"price"`
}

type VehicleRequest struct {
	Brand string  `json:"brand"`
	Model string  `json:"model"`
	Year  int64   `json:"year"`
	Price float64 `json:"price"`
}

type VehicleRequestUpdate struct {
	Brand string  `json:"brand,omitempty"`
	Model string  `json:"model,omitempty"`
	Year  int64   `json:"year,omitempty"`
	Price float64 `json:"price,omitempty"`
}

// Helper function untuk melakukan HTTP request
func doRequest(method, url string, body interface{}) (*http.Response, error) {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewBuffer(jsonData)
	} else {
		reqBody = bytes.NewBuffer([]byte{})
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	return client.Do(req)
}

// ==================== CREATE TESTS ====================

func TestCreateVehicle_Success(t *testing.T) {
	payload := VehicleRequest{
		Brand: "Toyota",
		Model: "Sigra",
		Year:  2024,
		Price: 1000000,
	}

	resp, err := doRequest("POST", baseURL+"/vehicle", payload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var response WebResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Status)
	assert.Equal(t, "success create vehicle", response.Message)
}

func TestCreateVehicle_ValidationFailed_BrandTooShort(t *testing.T) {
	payload := VehicleRequest{
		Brand: "P", // Kurang dari 5 karakter
		Model: "M411A",
		Year:  2024,
		Price: 1000000,
	}

	resp, err := doRequest("POST", baseURL+"/vehicle", payload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

func TestCreateVehicle_ValidationFailed_EmptyBrand(t *testing.T) {
	payload := VehicleRequest{
		Brand: "", // Required field kosong
		Model: "Sigra",
		Year:  2024,
		Price: 1000000,
	}

	resp, err := doRequest("POST", baseURL+"/vehicle", payload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

func TestCreateVehicle_ValidationFailed_ModelTooShort(t *testing.T) {
	payload := VehicleRequest{
		Brand: "Toyota",
		Model: "S", // Kurang dari 5 karakter
		Year:  2024,
		Price: 1000000,
	}

	resp, err := doRequest("POST", baseURL+"/vehicle", payload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

func TestCreateVehicle_ValidationFailed_YearTooLow(t *testing.T) {
	payload := VehicleRequest{
		Brand: "Toyota",
		Model: "Sigra",
		Year:  1800, // Kurang dari 1900
		Price: 1000000,
	}

	resp, err := doRequest("POST", baseURL+"/vehicle", payload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

func TestCreateVehicle_ValidationFailed_YearTooHigh(t *testing.T) {
	payload := VehicleRequest{
		Brand: "Toyota",
		Model: "Sigra",
		Year:  2026, // Lebih dari 2025
		Price: 1000000,
	}

	resp, err := doRequest("POST", baseURL+"/vehicle", payload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

func TestCreateVehicle_ValidationFailed_NegativePrice(t *testing.T) {
	payload := VehicleRequest{
		Brand: "Toyota",
		Model: "Sigra",
		Year:  2024,
		Price: -1000, // Price negatif
	}

	resp, err := doRequest("POST", baseURL+"/vehicle", payload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

// ==================== GET ALL TESTS ====================

func TestGetAllVehicles_Success(t *testing.T) {
	resp, err := doRequest("GET", baseURL+"/vehicle", nil)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response WebResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Status)
	assert.Equal(t, "success get vehicle", response.Message)
	assert.NotNil(t, response.Data)

	// Verify data is array
	dataArray, ok := response.Data.([]interface{})
	assert.True(t, ok)
	assert.GreaterOrEqual(t, len(dataArray), 0)

	// Verify structure of first item if exists
	if len(dataArray) > 0 {
		firstItem := dataArray[0].(map[string]interface{})
		assert.Contains(t, firstItem, "id")
		assert.Contains(t, firstItem, "brand")
		assert.Contains(t, firstItem, "model")
		assert.Contains(t, firstItem, "year")
		assert.Contains(t, firstItem, "price")
	}
}

// ==================== GET BY ID TESTS ====================

func TestGetVehicleByID_Success(t *testing.T) {

	// Ambil vehicle dengan ID tertentu (sesuaikan dengan ID yang ada)
	vehicleID := 9
	resp, err := doRequest("GET", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), nil)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response WebResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Status)
	assert.Equal(t, "success get vehicle by id", response.Message)
	assert.NotNil(t, response.Data)

	// Verify data structure
	dataMap := response.Data.(map[string]interface{})
	assert.Contains(t, dataMap, "id")
	assert.Contains(t, dataMap, "brand")
	assert.Contains(t, dataMap, "model")
	assert.Contains(t, dataMap, "year")
	assert.Contains(t, dataMap, "price")
}

func TestGetVehicleByID_NotFound(t *testing.T) {
	// Gunakan ID yang tidak ada
	vehicleID := 99999
	resp, err := doRequest("GET", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), nil)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
	assert.Equal(t, "vehicle not found", errorResponse.Error)
}

// ==================== UPDATE TESTS ====================

func TestUpdateVehicle_Success(t *testing.T) {
	// Pertama, buat vehicle baru
	createPayload := VehicleRequest{
		Brand: "Toyota",
		Model: "Avanza",
		Year:  2023,
		Price: 250000000,
	}
	createResp, err := doRequest("POST", baseURL+"/vehicle", createPayload)
	assert.NoError(t, err)
	createResp.Body.Close()

	// Update vehicle
	vehicleID := 10 // Sesuaikan dengan ID yang ada
	updatePayload := VehicleRequestUpdate{
		Brand: "Malangans",
		Model: "YNTKTS",
		Year:  2025,
		Price: 1500000,
	}

	resp, err := doRequest("PUT", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), updatePayload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response WebResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Status)
	assert.Equal(t, "success update vehicle", response.Message)
	assert.NotNil(t, response.Data)

	// Verify updated data
	dataMap := response.Data.(map[string]interface{})
	assert.Equal(t, "Malangans", dataMap["brand"])
	assert.Equal(t, "YNTKTS", dataMap["model"])
	assert.Equal(t, float64(2025), dataMap["year"])
	assert.Equal(t, float64(1500000), dataMap["price"])
}

func TestUpdateVehicle_NotFound(t *testing.T) {
	vehicleID := 99999 // ID yang tidak ada
	updatePayload := VehicleRequestUpdate{
		Brand: "Toyota",
		Model: "Camry",
		Year:  2024,
		Price: 500000000,
	}

	resp, err := doRequest("PUT", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), updatePayload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
	assert.Equal(t, "vehicle not found", errorResponse.Error)
}

func TestUpdateVehicle_ValidationFailed_BrandTooShort(t *testing.T) {
	vehicleID := 10 // Sesuaikan dengan ID yang ada
	updatePayload := VehicleRequestUpdate{
		Brand: "T", // Kurang dari 5 karakter
	}

	resp, err := doRequest("PUT", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), updatePayload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

func TestUpdateVehicle_ValidationFailed_ModelTooShort(t *testing.T) {
	vehicleID := 10
	updatePayload := VehicleRequestUpdate{
		Model: "X", // Kurang dari 5 karakter
	}

	resp, err := doRequest("PUT", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), updatePayload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

func TestUpdateVehicle_ValidationFailed_YearInvalid(t *testing.T) {
	vehicleID := 10
	updatePayload := VehicleRequestUpdate{
		Year: 1800, // Kurang dari 1900
	}

	resp, err := doRequest("PUT", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), updatePayload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

func TestUpdateVehicle_ValidationFailed_NegativePrice(t *testing.T) {
	vehicleID := 10
	updatePayload := VehicleRequestUpdate{
		Price: -5000, // Price negatif
	}

	resp, err := doRequest("PUT", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), updatePayload)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
}

// ==================== DELETE TESTS ====================

func TestDeleteVehicle_Success(t *testing.T) {
	// Pertama, buat vehicle baru
	createPayload := VehicleRequest{
		Brand: "Honda",
		Model: "Civic",
		Year:  2024,
		Price: 450000000,
	}
	createResp, err := doRequest("POST", baseURL+"/vehicle", createPayload)
	assert.NoError(t, err)
	createResp.Body.Close()

	// Delete vehicle
	vehicleID := 11 // Sesuaikan dengan ID yang baru dibuat
	resp, err := doRequest("DELETE", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), nil)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response WebResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Status)
	assert.Equal(t, "success delete vehicle", response.Message)
	assert.Nil(t, response.Data)
}

func TestDeleteVehicle_NotFound(t *testing.T) {
	vehicleID := 99999 
	resp, err := doRequest("DELETE", fmt.Sprintf("%s/vehicle/%d", baseURL, vehicleID), nil)
	assert.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var errorResponse ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResponse)
	assert.NoError(t, err)
	assert.NotNil(t, errorResponse.Error)
	assert.Equal(t, "vehicle not found", errorResponse.Error)
}