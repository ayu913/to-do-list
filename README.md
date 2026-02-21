# To-Do List API

A professional REST API for managing to-do items built with Go using Fiber framework. Features CRUD operations, due date-based sorting, and PostgreSQL backend with clean architecture separation.

## Technology Stack

- **Language**: Go 1.26
- **Framework**: Go Fiber v2.52.11 (High-performance HTTP framework)
- **Database**: PostgreSQL 15 only
- **Architecture**: Clean architecture with separation of concerns
- **Testing**: Comprehensive SQL-mocked tests with 93.3% code coverage
- **Containerization**: Docker & Docker Compose for orchestration

## Architecture

```
├── constants/        # Application constants
├── controllers/      # HTTP request handlers
├── models/          # Data structures
├── routes/          # Route registration
├── service/         # Service interface abstraction
├── storage/         # PostgreSQL data layer
├── utils/           # Utility functions
├── test/            # Comprehensive test suite (93 tests, 93.3% coverage)
│   ├── test_helpers.go       # Mock data and test utilities
│   ├── controller_test.go    # Controller tests with sqlmock
│   ├── models_test.go        # Model validation tests
│   ├── routes_test.go        # Route registration tests
│   ├── service_test.go       # Service interface tests
│   ├── constants_test.go     # Constants validation tests
│   └── utils_test.go         # Utility function tests
├── main.go          # Entry point with .env configuration
├── docker-compose.yml # Multi-container orchestration
└── Dockerfile       # Multi-stage build
```

## Features

- ✅ Create, read, update, delete to-do items
- ✅ Sort items by due date (earliest first)
- ✅ Filter to exclude/include completed tasks
- ✅ PostgreSQL database backend only
- ✅ Environment-based configuration (.env file)
- ✅ Comprehensive test coverage: **93.3% of statements**
- ✅ Error handling and input validation
- ✅ Clean architecture with dependency injection
- ✅ Go Fiber framework for fast HTTP handling
- ✅ Docker containerization with health checks
- ✅ SQL-mocked tests (DATA-DOG/go-sqlmock)

## API Endpoints

### Create To-Do
```
POST /todos/create
Content-Type: application/json

{
  "task": "Complete project",
  "due_date": "2026-02-28T10:00:00Z"
}
```

### Get To-Do
```
GET /todos/get?id=<todo-id>
```

### List To-Dos
```
GET /todos/list
GET /todos/list?include_completed=true
```

### Update To-Do
```
PUT /todos/update?id=<todo-id>
Content-Type: application/json

{
  "task": "Updated task",
  "due_date": "2026-03-01T10:00:00Z",
  "completed": true
}
```

### Delete To-Do
```
DELETE /todos/delete?id=<todo-id>
```

## Running Locally

### Prerequisites
- Go 1.26 or higher
- PostgreSQL 15 (Docker recommended)
- Docker & Docker Compose (optional)

### Quick Start with Docker
```bash
docker-compose up --build
```

This will start:
- **PostgreSQL Database** on port 5432
- **Go Fiber API** on port 8080

### Running Without Docker

1. **Set up PostgreSQL:**
```bash
# Create database
createdb todolist

# Set environment variables
export STORAGE_TYPE=postgres
export DATABASE_URL="postgres://postgres:password@localhost:5432/todolist?sslmode=disable"
```

2. **Run the application:**
```bash
go run main.go
```

3. **API is available at:** `http://localhost:8080`

## Testing

### Run All Tests with Coverage
```bash
go test ./test -v -cover
```

**Current Coverage: 93.3%** ✅

### Test Structure
All tests are centralized in the `/test` folder using SQL mocking (DATA-DOG/go-sqlmock):

- **93 test cases** covering:
  - Controllers (15 tests with HTTP request/response mocking)
  - Models (15 tests for data structure validation)
  - Routes (9 tests for endpoint registration)
  - Services (8 tests for interface compliance)
  - Constants (13 tests for configuration validation)
  - Utilities (12 tests for helper functions) - **100% coverage**

### Run Specific Test Suite
```bash
go test ./test -v -run TestCreateTodo
go test ./test -v -run TestList
```

### Generate Coverage Report
```bash
go test ./test -v -cover -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Building

### Local Build
```bash
go build -o todo-api main.go
./todo-api
```

### Docker Build
```bash
docker build -t todo-api:latest .
docker run -p 8080:8080 todo-api:latest
```

## Dependencies

```
go 1.26

require (
  github.com/DATA-DOG/go-sqlmock v1.5.2
  github.com/gofiber/fiber/v2 v2.52.11
  github.com/google/uuid v1.x.x
  github.com/joho/godotenv v1.5.x
  github.com/lib/pq (PostgreSQL driver)
)
```

## Database Setup

The database is automatically initialized on first run. Schema:

```sql
CREATE TABLE IF NOT EXISTS todos (
    id VARCHAR(36) PRIMARY KEY,
    task TEXT NOT NULL,
    due_date TIMESTAMP NOT NULL,
    completed BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
```

## Environment Configuration

Create a `.env` file in the project root:

```env
STORAGE_TYPE=postgres
DATABASE_URL=postgres://postgres:password@localhost:5432/todolist?sslmode=disable
PORT=:8080
```

**Note:** Only PostgreSQL is supported (database-only mode)

## Project Components

### Models (`models/`)
- `TodoItem` - Data structure for todo items
- `CreateTodoRequest` - Request body for creation
- `UpdateTodoRequest` - Request body for updates
- `ListTodosQuery` - Query parameters for filtering

### Controllers (`controllers/`)
- HTTP request handlers for all CRUD operations
- Input validation and error handling
- Response formatting using utils

### Service (`service/`)
- `TodoService` interface - Abstract service contract
- Error definitions (`ErrNotFound`, `ErrInvalidID`, etc.)
- Implementation: `PostgresStorage`

### Storage (`storage/`)
- `PostgreSQL` implementation using standard `database/sql`
- UUID generation for todo items
- Context-aware database operations

### Routes (`routes/`)
- Fiber route registration
- Five main endpoints (Create, Get, List, Update, Delete)

### Utils (`utils/`)
- `WriteJSON()` - JSON response helper
- `WriteError()` - Error response helper
- `GetQuery()` - Query parameter helper
- `GetContextTimeout()` - Context timeout constant
- `IsIncludeCompleted()` - Boolean query parameter helper

### Constants (`constants/`)
- `ContextTimeout` - 5-second timeout for operations
- `DefaultPort` - Application port (`:8080`)
- `StorageTypePostgres` - Storage backend identifier
- `ContentTypeJSON` - JSON content type header

## Response Examples

### Success Response (200 OK)
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "task": "Complete project documentation",
  "due_date": "2026-02-28T10:00:00Z",
  "completed": false,
  "created_at": "2026-02-21T09:30:00Z",
  "updated_at": "2026-02-21T09:30:00Z"
}
```

### Error Response (400 Bad Request)
```json
{
  "error": "Task cannot be empty"
}
```

### Created Response (201 Created)
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "task": "New task",
  "due_date": "2026-02-28T10:00:00Z",
  "completed": false,
  "created_at": "2026-02-21T09:30:00Z",
  "updated_at": "2026-02-21T09:30:00Z"
}
```

## Troubleshooting

### Database Connection Issues
```bash
# Check PostgreSQL is running
docker ps | grep postgres

# Verify connection string in .env
cat .env

# Check logs
docker logs <container-name>
```

### Port Already in Use
```bash
# Change port in .env or run with different port
PORT=:8081 go run main.go
```

## Contributing

1. Write tests for new features (target: 90%+ coverage)
2. All tests in `/test` folder using sqlmock for database mocking
3. Follow existing code structure and conventions
4. Ensure all tests pass before committing

## License

MIT Licensejson
{
  "error": "Task cannot be empty"
}
```

## License

MIT
