# Property Listing API

A production-ready property listing API built with Beego (Go) that aggregates data from external property services. This API fetches property IDs by location and retrieves detailed property information, transforming and normalizing the data into a clean, structured format.

## Features

- ✅ RESTful API design with clean endpoints
- ✅ API key authentication via headers
- ✅ Comprehensive request validation
- ✅ Robust error handling (400, 401, 502, 500)
- ✅ HTTP client connection pooling for performance
- ✅ Structured logging with different log levels
- ✅ Configuration management via app.conf
- ✅ Data transformation and normalization
- ✅ Order-preserving property aggregation

## Project Structure
```
property-listing-api/
├── conf/
│   └── app.conf                    # Application configuration
├── controllers/
│   └── property_controller.go      # HTTP request handlers
├── routers/
│   └── router.go                   # Route definitions
├── services/
│   ├── location_service.go         # Location API integration
│   ├── property_service.go         # Property API integration & transformation
│   └── http_client.go              # HTTP client with connection pooling
├── models/
│   └── property_response.go        # Response data structures
├── utils/
│   └── validator.go                # Request validation logic
├── .env                            # Environment variables (API key)
├── .gitignore                      # Git ignore rules
├── main.go                         # Application entry point
├── go.mod                          # Go module dependencies
└── README.md                       # This file
```

## Prerequisites

- **Go**: Version 1.21 or higher
- **Operating System**: Ubuntu (or any Linux distribution)
- **Network Access**: Access to local property service APIs at `192.168.0.35:8099`

## Installation

### Option 1: Using the Setup Script

1. Download and run the setup script:
```bash
chmod +x setup.sh
./setup.sh
```

2. Navigate to the project directory:
```bash
cd property-listing-api
```

3. Download dependencies:
```bash
go mod download
go mod tidy
```

### Option 2: Manual Setup

1. Create the project directory and structure:
```bash
mkdir -p property-listing-api/{conf,controllers,routers,services,models,utils}
cd property-listing-api
```

2. Copy all source files to their respective directories

3. Initialize Go module:
```bash
go mod init property-listing-api
go mod tidy
```

## Configuration

### Application Configuration

Edit `conf/app.conf`:
```ini
appname = property-listing-api
httpport = 8080
runmode = dev
autorender = false
copyrequestbody = true
EnableDocs = true

# API Key
api_key = 63f4945d921d599f27ae4fdf5bada3f1

# External Services
location_service_url = http://192.168.0.35:8099/api
property_service_url = http://192.168.0.35:8099/api

# HTTP Client Settings
http_timeout = 30
max_idle_conns = 100
max_idle_conns_per_host = 10
```

### API Key Configuration

The API key is stored in two places:
- `.env` file (for environment-based configuration)
- `conf/app.conf` (for application configuration)

**Default API Key**: `63f4945d921d599f27ae4fdf5bada3f1`

### External Service URLs

The API connects to two external services:
1. **Location Service**: `http://192.168.0.35:8099/api/:location`
2. **Property Service**: `http://192.168.0.35:8099/api/:propertyID`

## Running the API

### Development Mode
```bash
go run main.go
```

The API will start on `http://localhost:8080`

### Production Build
```bash
go build -o property-listing-api
./property-listing-api
```

### Custom Port

To run on a different port, edit `conf/app.conf`:
```ini
httpport = 9090
```

## API Endpoints

### 1. Get Properties by Location

Retrieves a list of properties for a specified location.

**Endpoint**: `GET /v1/properties`

**Headers**:
```
x-api-key: 63f4945d921d599f27ae4fdf5bada3f1
```

**Query Parameters**:
| Parameter | Type    | Required | Description |
|-----------|---------|----------|-------------|
| location  | string  | Yes      | Colon-separated location (e.g., `usa:florida:destin`) |
| items     | boolean | Yes      | Must be `true` to fetch properties |

**Example Request**:
```bash
curl -X GET "http://localhost:8080/v1/properties?location=usa:florida:destin&items=true" \
  -H "x-api-key: 63f4945d921d599f27ae4fdf5bada3f1"
```

**Success Response** (200 OK):
```json
{
  "Items": [
    {
      "ID": "HA-3214929723",
      "Feed": 12,
      "Published": true,
      "GeoInfo": {
        "Categories": [
          {
            "Name": "USA",
            "Slug": "usa",
            "Type": "country",
            "Display": ["usa"]
          },
          {
            "Name": "Florida",
            "Slug": "usa/florida",
            "Type": "state",
            "Display": ["usa", "florida"]
          }
        ],
        "City": "Destin",
        "Country": "USA",
        "CountryCode": "US",
        "Display": "Crystal Beach, Destin, Florida, USA",
        "LocationID": "553248635976474607",
        "Lat": "30.382611",
        "Lng": "-86.431147",
        "Slug": "usa/florida/destin/crystal-beach"
      },
      "Property": {
        "Amenities": {
          "1": "Air Conditioner",
          "2": "Balcony/Terrace",
          "3": "Bedding/Linens",
          "4": "Child Friendly",
          "5": "Internet"
        },
        "Counts": {
          "Bedroom": 3,
          "Bathroom": 2,
          "Occupancy": 6
        },
        "FeatureImage": "new-listing-specials-cor-us-destin-ha-3214929723-0.jpg",
        "IsPetFriendly": false,
        "MinStay": 1,
        "PropertyName": "New Listing Specials! Coral Reef #12",
        "PropertySlug": "usa/florida/destin/crystal-beach",
        "PropertyType": "Condo",
        "PropertyTypeCategoryId": "Condo",
        "RoomSize": 820
      },
      "Partner": {
        "ID": "4929723",
        "OwnerID": "122339524",
        "Archived": ["VRBO", "EP"],
        "PropertyType": "Condo",
        "URL": "https://www.vrbo.com/search?regionId=553248635976474607"
      }
    }
  ]
}
```

**Error Responses**:

**400 Bad Request** - Validation Error:
```json
{
  "error": "location parameter is required"
}
```
```json
{
  "error": "items parameter must be true"
}
```

**401 Unauthorized** - Authentication Error:
```json
{
  "error": "invalid API key"
}
```

**502 Bad Gateway** - External Service Error:
```json
{
  "error": "failed to fetch property IDs from location service"
}
```

**500 Internal Server Error**:
```json
{
  "error": "unexpected server error"
}
```

### 2. Health Check

Checks if the API service is running.

**Endpoint**: `GET /health`

**Example Request**:
```bash
curl http://localhost:8080/health
```

**Response** (200 OK):
```json
{
  "status": "healthy",
  "service": "property-listing-api"
}
```

## API Behavior

### Data Flow

1. **Validation**: Request parameters are validated (API key, location, items parameter)
2. **Location Lookup**: Calls Location Service API to fetch property IDs for the location
3. **Property Fetching**: For each property ID (in order):
   - Calls Property Service API to get property details
   - Transforms external API response to internal model
   - Normalizes data structure
4. **Aggregation**: Combines all property data into a single response
5. **Response**: Returns formatted JSON response

### Data Transformation

The API transforms external property data:
- **Categories**: Parsed from JSON string to structured array
- **Coordinates**: Extracted from lonlat object to separate Lat/Lng fields
- **Amenities**: Mapped to numbered keys for consistent ordering
- **PropertySlug**: Set to the last category's slug value
- **GeoInfo.Slug**: Set to the deepest location category slug

### Error Handling

- **Validation errors**: Return 400 with descriptive error message
- **Authentication errors**: Return 401 for invalid API key
- **External service errors**: Return 502 when upstream services fail
- **Partial failures**: Properties that fail to fetch are logged but don't break the entire request
- **Internal errors**: Return 500 for unexpected server issues

## Testing

### Test Valid Request
```bash
curl -X GET "http://localhost:8080/v1/properties?location=usa:florida:destin&items=true" \
  -H "x-api-key: 63f4945d921d599f27ae4fdf5bada3f1"
```

### Test Missing API Key
```bash
curl -X GET "http://localhost:8080/v1/properties?location=usa:florida:destin&items=true"
```

Expected: `{"error":"x-api-key header is required"}`

### Test Invalid API Key
```bash
curl -X GET "http://localhost:8080/v1/properties?location=usa:florida:destin&items=true" \
  -H "x-api-key: invalid-key"
```

Expected: `{"error":"invalid API key"}`

### Test Missing Location
```bash
curl -X GET "http://localhost:8080/v1/properties?items=true" \
  -H "x-api-key: 63f4945d921d599f27ae4fdf5bada3f1"
```

Expected: `{"error":"location parameter is required"}`

### Test Invalid Items Parameter
```bash
curl -X GET "http://localhost:8080/v1/properties?location=usa:florida:destin&items=false" \
  -H "x-api-key: 63f4945d921d599f27ae4fdf5bada3f1"
```

Expected: `{"error":"items parameter must be true"}`

### Test Health Check
```bash
curl http://localhost:8080/health
```

Expected: `{"status":"healthy","service":"property-listing-api"}`

## Logging

The API uses structured logging with multiple log levels:

- **INFO**: General information (startup, request received, properties fetched)
- **WARNING**: Validation failures, skipped properties
- **ERROR**: Service errors, parsing errors, HTTP failures
- **DEBUG**: Detailed request/response information (enabled in dev mode)

**Example logs**:
```
2025/01/26 10:30:45 [I] Starting Property Listing API on port 8080
2025/01/26 10:30:45 [I] API Key configured: 63f4945d92...
2025/01/26 10:31:12 [I] Received request - Location: usa:florida:destin, Items: true
2025/01/26 10:31:12 [I] Fetching property IDs from: http://192.168.0.35:8099/api/usa:florida:destin
2025/01/26 10:31:12 [I] Fetched 24 property IDs
2025/01/26 10:31:15 [I] Successfully fetched 24 out of 24 properties
2025/01/26 10:31:15 [I] Successfully returned 24 properties
```

## Development

### Code Structure

- **Controllers**: Handle HTTP requests and responses
- **Services**: Business logic and external API integration
- **Models**: Data structures and type definitions
- **Utils**: Validation and helper functions
- **Routers**: URL routing configuration

### Adding New Features

1. **New validation rules**: Update `utils/validator.go`
2. **New data transformations**: Update `services/property_service.go`
3. **New endpoints**: Add routes in `routers/router.go` and handlers in controllers

### Best Practices

- All external API calls include error handling
- HTTP client uses connection pooling for performance
- Logs include request context for debugging
- Configuration is centralized in `conf/app.conf`
- Input is validated and sanitized before processing

## Troubleshooting

### "connection refused" error

**Problem**: Cannot connect to external services at `192.168.0.35:8099`

**Solution**: 
- Verify the external services are running
- Check network connectivity: `ping 192.168.0.35`
- Verify the correct port: `curl http://192.168.0.35:8099/health`

### "missing go.sum entry" error

**Problem**: Missing dependency checksums

**Solution**:
```bash
go mod download
go mod tidy
```

### "unused import" error

**Problem**: Imported package not used in code

**Solution**: Remove the unused import or use the package

### Port already in use

**Problem**: Port 8080 is already occupied

**Solution**: Change the port in `conf/app.conf`:
```ini
httpport = 9090
```

### Empty response with 200 status

**Problem**: No properties returned for valid location

**Solution**: 
- Verify the location exists in the external service
- Check logs for skipped properties
- Ensure external APIs are returning valid data

## Performance

- **HTTP Connection Pooling**: Reuses connections for better performance
- **Concurrent Safe**: HTTP client is safe for concurrent use
- **Timeout Management**: 30-second timeout prevents hanging requests
- **Efficient Memory**: Connection pool limits prevent resource exhaustion

## Security

- **API Key Authentication**: All endpoints require valid API key
- **Input Validation**: All inputs are validated and sanitized
- **No Sensitive Logging**: API keys are masked in logs
- **Error Messages**: Don't expose internal implementation details

## License

MIT License

## Support

For issues or questions:
1. Check the logs for error details
2. Verify configuration in `conf/app.conf`
3. Test external services independently
4. Review the troubleshooting section

## Changelog

### Version 1.0.0 (Current)
- Initial release
- Property listing by location
- API key authentication
- Data transformation and normalization
- Health check endpoint
- Comprehensive error handling
- Structured logging