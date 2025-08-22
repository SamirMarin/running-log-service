# Running Log Service

A Go microservice for tracking running activities. This service provides endpoints to create, read, update, and delete running log entries, as well as retrieve summary statistics.

## Features

- **CRUD Operations**: Create, read, update, and delete running log entries
- **Distance Units**: Support for both kilometers (km) and miles (mi)
- **Summary Statistics**: Get total distance, last 7 days, and current month totals
- **In-Memory Storage**: Prototype implementation with dummy data (no database required)
- **User Support**: Ready for future user management service integration
- **CORS Support**: Full cross-origin support for frontend integration

## API Endpoints

### Base URL
```
http://localhost:8080/api
```

### 1. Get All Runs
```
GET /runs
```
Returns all running log entries for the current user.

**Response:**
```json
[
  {
    "id": "1",
    "user_id": "default-user",
    "date": "2024-04-23T00:00:00Z",
    "title": "Morning Run",
    "distance": 5.0,
    "unit": "km",
    "description": "Easy run around the neighborhood",
    "created_at": "2024-04-23T10:00:00Z",
    "updated_at": "2024-04-23T10:00:00Z"
  }
]
```

### 2. Create New Run
```
POST /runs
```

**Request Body:**
```json
{
  "date": "2024-04-24",
  "title": "Evening Run",
  "distance": 8.5,
  "unit": "km",
  "description": "Moderate pace run in the park"
}
```

**Response:** Returns the created run with generated ID and timestamps.

### 3. Get Specific Run
```
GET /runs/{id}
```
Returns a specific running log entry by ID.

### 4. Update Run
```
PUT /runs/{id}
```

**Request Body:** Same format as create, but all fields are optional.

### 5. Delete Run
```
DELETE /runs/{id}
```
Deletes a running log entry.

### 6. Get Summary Statistics
```
GET /runs/summary
```

**Response:**
```json
{
  "total_km": 52.8,
  "last_7_days_km": 19.3,
  "this_month_km": 41.0
}
```

## Data Models

### Run
```go
type Run struct {
    ID          string       `json:"id"`
    UserID      string       `json:"user_id"`
    Date        time.Time    `json:"date"`
    Title       string       `json:"title"`
    Distance    float64      `json:"distance"`
    Unit        DistanceUnit `json:"unit"`
    Description string       `json:"description"`
    CreatedAt   time.Time    `json:"created_at"`
    UpdatedAt   time.Time    `json:"updated_at"`
}
```

### Distance Units
- `"km"` - Kilometers
- `"mi"` - Miles

## Running the Service

1. **Install Go** (version 1.24.3 or later)

2. **Run the service:**
   ```bash
   go run main.go
   ```

3. **Service will start on:** `http://localhost:8080`

## Testing the API

### Using curl:

**Get all runs:**
```bash
curl http://localhost:8080/api/runs
```

**Create a new run:**
```bash
curl -X POST http://localhost:8080/api/runs \
  -H "Content-Type: application/json" \
  -d '{
    "date": "2024-04-24",
    "title": "Test Run",
    "distance": 10.0,
    "unit": "km",
    "description": "Test run for API"
  }'
```

**Get summary:**
```bash
curl http://localhost:8080/api/runs/summary
```

## Project Structure

```
running-log-service/
├── main.go                    # Main entry point
├── go.mod                     # Go module file
├── internal/
│   ├── models/
│   │   └── run.go            # Data models
│   ├── storage/
│   │   ├── storage.go        # Storage interface
│   │   │   └── inmemory.go   # In-memory implementation
│   ├── handlers/
│   │   └── runs.go           # HTTP handlers
│   └── middleware/
│       └── cors.go           # CORS middleware
└── README.md                  # This file
```

## Future Enhancements

- **Database Integration**: Replace in-memory storage with PostgreSQL/MySQL
- **User Management**: Integration with user management service
- **Authentication**: JWT-based authentication
- **Search & Filtering**: Advanced query capabilities
- **Data Export**: CSV/JSON export functionality
- **Metrics**: Performance monitoring and logging

## Notes

- Currently uses a hardcoded user ID (`"default-user"`) for prototype purposes
- All distances in summary statistics are converted to kilometers
- Date format expected: `YYYY-MM-DD`
- No authentication required for prototype (will be added in future iterations)
- CORS is enabled for all origins (`*`) for development purposes



