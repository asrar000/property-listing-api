# Property Listing API

A production-ready property listing API built with Beego (Go) that aggregates data from external property services.

## Features

- ✅ RESTful API design
- ✅ API key authentication
- ✅ Request validation
- ✅ Error handling
- ✅ HTTP client connection pooling
- ✅ Structured logging
- ✅ Configuration management

## Project Structure

```
property-listing-api/
├── conf/
│   └── app.conf          # Application configuration
├── controllers/
│   └── property_controller.go
├── routers/
│   └── router.go
├── services/
│   ├── location_service.go
│   ├── property_service.go
│   └── http_client.go
├── models/
│   └── property_response.go
├── utils/
│   └── validator.go
├── .env                   # Environment variables (API key)
├── main.go
└── go.mod
```

## Prerequisites

- Go 1.21 or higher
- Ubuntu (or any Linux distribution)

## Installation

1. Run the setup script:
```bash
chmod +x setup.sh
./setup.sh
```

2. Install dependencies:
```bash
cd property-listing-api
go mod download
```

## Configuration

### API Key
The API key is stored in `.env` and `conf/app.conf`:
```
API_KEY=63f4945d921d599f27ae4fdf5bada3f1
```

### External Services
Configure in `conf/app.conf`:
```ini
location_service_url = http://192.168.0.35:8099/api
property_service_url = http://192.168.0.35:8099/api
```

## Running the API

```bash
go run main.go
```

The API will start on `http://localhost:8080`

## API Endpoints

### 1. Get Properties by Location

**Endpoint:** `GET /v1/properties`

**Headers:**
```
x-api-key: 63f4945d921d599f27ae4fdf5bada3f1
```

**Query Parameters:**
- `location` (required): Colon-separated location (e.g., `usa:florida:destin`)
- `items` (required): Must be `true`

**Example Request:**
```bash
curl -X GET "http://localhost:8080/v1/properties?location=usa:florida:destin&items=true" \
  -H "x-api-key: 63f4945d921d599f27ae4fdf5bada3f1"
```

**Success Response (200):**
```json
{
  "Items": [
    {
      "ID": "BC-12810439",
      "Feed": 11,
      "Published": true,
      "GeoInfo": { ... },
      "Property": { ... },
      "Partner": { ... }
    }
  ]
}
```

**Error Responses:**

400 - Validation Error:
```json
{
  "error": "location parameter is required"
}
```

401 - Authentication Error:
```json
{
  "error": "invalid API key"
}
```

502 - External Service Error:
```json
{
  "error": "failed to fetch property IDs from location service"
}
```

### 2. Health Check

**Endpoint:** `GET /health`

**Example Request:**
```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "healthy",
  "service": "property-listing-api"
}
```

## Testing

### Test with valid request:
```bash
curl -X GET "http://localhost:8080/v1/properties?location=usa:florida&items=true" \
  -H "x-api-key: 63f4945d921d599f27ae4fdf5bada3f1"
```

### Test validation errors:

Missing API key:
```bash
curl -X GET "http://localhost:8080/v1/properties?location=usa:florida&items=true"
```

Invalid items parameter:
```bash
curl -X GET "http://localhost:8080/v1/properties?location=usa:florida&items=false" \
  -H "x-api-key: 63f4945d921d599f27ae4fdf5bada3f1"
```

## Development

### Build for production:
```bash
go build -o property-listing-api
./property-listing-api
```

### Run with custom port:
Edit `conf/app.conf`:
```ini
httpport = 9090
```

## Logging

Logs are written to console with different levels:
- INFO: General information
- WARNING: Validation failures, skipped properties
- ERROR: Service errors, parsing errors
- DEBUG: Detailed request/response information

## Error Handling

The API implements comprehensive error handling:
1. Request validation errors (400)
2. Authentication errors (401)
3. External service errors (502)
4. Internal server errors (500)

## Security

- API key authentication on all endpoints
- Input validation and sanitization
- No sensitive data in logs
- Connection pooling to prevent resource exhaustion

## License

MIT
