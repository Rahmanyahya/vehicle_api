# 🚗 Vehicle CRUD API Documentation

> Complete API documentation for Vehicle Management System

---

## 🌐 Base URL

```
{{BASE_URL}}
```

---

## 📋 Endpoints Overview

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/vehicles` | Create new vehicle |
| GET | `/vehicles` | Get all vehicles |
| GET | `/vehicles/:id` | Get vehicle by ID |
| PUT | `/vehicles/:id` | Update vehicle |
| DELETE | `/vehicles/:id` | Delete vehicle |

---

## ✨ Create Vehicle

**POST** `/vehicles`

Create a new vehicle record.

### 📤 Request Body

```json
{
  "brand": "Toyota",
  "model": "Sigra",
  "year": 2024,
  "price": 1000000
}
```

### ✅ Success Response (201 Created)

```json
{
  "message": "success create vehicle",
  "status": true,
  "data": null
}
```

### ❌ Error Response (400 Bad Request)

```json
{
  "error": {
    "brand": "brand must be at least 5 characters"
  }
}
```

### 📝 Validation Rules
- `brand` - Minimum 5 characters
- `model` - Required
- `year` - Required, numeric
- `price` - Required, numeric

---

## 📖 Get All Vehicles

**GET** `/vehicles`

Retrieve all vehicles with optional search functionality.

### 🔍 Query Parameters (Optional)

| Parameter | Type | Description |
|-----------|------|-------------|
| `search` | string | Search vehicles by brand or model |

### 📌 Example Request

```bash
GET {{BASE_URL}}/vehicles
GET {{BASE_URL}}/vehicles?brand=Toyota&search=sigra
```

### ✅ Success Response (200 OK)

```json
{
  "message": "success get vehicle",
  "status": true,
  "data": [
    {
      "id": 1,
      "brand": "Toyota",
      "model": "Sigra",
      "year": 2024,
      "Price": 1000000
    },
    {
      "id": 2,
      "brand": "Ferari",
      "model": "Aventador",
      "year": 2024,
      "Price": 1000000
    },
    {
      "id": 3,
      "brand": "Lamborgini",
      "model": "XXR",
      "year": 2024,
      "Price": 1000000
    },
    {
      "id": 4,
      "brand": "Lamborgini",
      "model": "Fanchiano",
      "year": 2024,
      "Price": 1000000
    },
    {
      "id": 5,
      "brand": "BMW",
      "model": "M4",
      "year": 2024,
      "Price": 1000000
    },
    {
      "id": 6,
      "brand": "PORCHE",
      "model": "M4",
      "year": 2024,
      "Price": 1000000
    },
    {
      "id": 7,
      "brand": "PAGANI",
      "model": "M411A",
      "year": 2024,
      "Price": 1000000
    }
  ]
}
```


---

## 🔍 Get Vehicle by ID

**GET** `/vehicles/:id`

Retrieve a specific vehicle by its ID.

### 🎯 Path Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `id` | integer | Vehicle ID |

### 📌 Example Request

```bash
GET {{BASE_URL}}/vehicles/1
```

### ✅ Success Response (200 OK)

```json
{
  "message": "success get vehicle by id",
  "status": true,
  "data": {
    "id": 1,
    "brand": "Toyota",
    "model": "Sigra",
    "year": 2024,
    "Price": 1000000
  }
}
```

### ❌ Error Response (404 Not Found)

```json
{
  "message": "vehicle not found",
}
```

---

## ✏️ Update Vehicle

**PUT** `/vehicles/:id`

Update an existing vehicle record.

### 🎯 Path Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `id` | integer | Vehicle ID |

### 📤 Request Body

```json
{  
  "brand": "Malangans",
  "model": "YNTKTS",
  "year": 2025,
  "price": 1500000
}
```

### 📌 Example Request

```bash
PUT {{BASE_URL}}/vehicles/1
Content-Type: application/json

{
  "brand": "Malangans",
  "model": "YNTKTS",
  "year": 2025,
  "price": 1500000
}
```

### ✅ Success Response (200 OK)

```json
{
  "message": "success update vehicle",
  "status": true,
  "data": {
    "id": 1,
    "brand": "Malangans",
    "model": "YNTKTS",
    "year": 2025,
    "Price": 1500000
  }
}
```

### ❌ Error Response (404 Not Found)

```json
{
  "message": "vehicle not found",
}
```

---

## 🗑️ Delete Vehicle

**DELETE** `/vehicles/:id`

Delete a vehicle record.

### 🎯 Path Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `id` | integer | Vehicle ID |

### 📌 Example Request

```bash
DELETE {{BASE_URL}}/vehicle/1
```

### ✅ Success Response (200 OK)

```json
{
  "message": "success delete vehicle"
}
```

### ❌ Error Response (404 Not Found)

```json
{
  "message": "vehicle not found",
}
```

---

## 📊 Data Model

### Vehicle Object

```typescript
{
  id: number;           // Auto-generated unique identifier
  brand: string;        // Vehicle brand (min 5 characters)
  model: string;        // Vehicle model
  year: number;         // Manufacturing year
  Price: number;        // Vehicle price
}
```

---

## 🔐 Status Codes

| Code | Description |
|------|-------------|
| 200 | ✅ OK - Request successful |
| 201 | ✨ Created - Resource created successfully |
| 400 | ❌ Bad Request - Invalid request data or validation error |
| 404 | 🔍 Not Found - Resource not found |
| 500 | ⚠️ Internal Server Error - Server error |

---

## 🧪 Testing with cURL

### Create Vehicle
```bash
curl -X POST {{BASE_URL}}/vehicles \
  -H "Content-Type: application/json" \
  -d '{
    "brand": "Toyota",
    "model": "Sigra",
    "year": 2024,
    "price": 1000000
  }'
```

### Get All Vehicles
```bash
curl -X GET {{BASE_URL}}/vehicles
```

### Get Vehicle by ID
```bash
curl -X GET {{BASE_URL}}/vehicles/1
```

### Update Vehicle
```bash
curl -X PUT {{BASE_URL}}/vehicles/1 \
  -H "Content-Type: application/json" \
  -d '{
    "brand": "Malangans",
    "model": "YNTKTS",
    "year": 2025,
    "price": 1500000
  }'
```

### Delete Vehicle
```bash
curl -X DELETE {{BASE_URL}}/vehicles/1
```

---

## 📝 Notes

- All request and response bodies use `application/json` content type
- The `Price` field in responses uses capital 'P' (as per API implementation)
- Validation errors return specific field-level error messages
- Search functionality is case-sensitive

---

Made with 💙 by Yahya Az Zyahabby Rahman | rahmanyahya647@gmail.com