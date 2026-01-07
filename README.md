# Employee Management API

RESTful API built with **strict Test-Driven Development** methodology.

## Features
- ✅ Complete CRUD operations for employees
- ✅ Salary calculation with TDS (India: 10%, USA: 12%, Others: 0%)
- ✅ Salary statistics by country (min, max, average)
- ✅ Average salary by job title
- ✅ Comprehensive test coverage (46 tests)
- ✅ Clean architecture (DAO → Service → Handler)

## Quick Start
```bash
go mod download
go run internal/cmd/main.go
```

## Run Tests
```bash
go test ./... -v
```

## API Endpoints

**Base URL:** `http://localhost:8080/api/v1`

### CRUD Operations
- `POST /employees` - Create employee
- `GET /employees` - Get all employees
- `GET /employees/:id` - Get by ID
- `PUT /employees/:id` - Update employee
- `DELETE /employees/:id` - Delete employee

### Salary Operations
- `GET /employees/:id/salary` - Calculate net salary
- `GET /salary-stats?country=India` - Salary stats by country
- `GET /salary-average?jobTitle=Developer` - Average by job title

## TDD Methodology

This project was built feature-by-feature with strict TDD cycles:

**For each feature:**
1. 🔴 **RED** - Write failing test
2. 🟢 **GREEN** - Minimal implementation to pass
3. 🔵 **REFACTOR** - Improve code quality

**Development Flow:**
- DAO Layer: Database tests → Implementation
- Service Layer: Business logic tests → Validation
- Handler Layer: HTTP tests → Error handling
- Integration: Router → Main application

## Implementation Details

### AI Usage

This project leveraged AI tools for accelerated development:

**GitHub Copilot:**
- Code completion and boilerplate generation
- Test case suggestions
- Common patterns and idioms

**Claude/ChatGPT:**
- Architecture design discussions
- Complex business logic implementation
- Comprehensive test scenario generation
- Documentation and README creation

**Specific AI Contributions:**
1. **Scaffolding** - Generated initial project structure
2. **Test Generation** - Created comprehensive test suites with edge cases
3. **Error Handling** - Suggested proper error patterns
4. **SQL Queries** - NULL handling in aggregate functions
5. **Documentation** - OpenAPI spec and usage examples

**Manual Work:**
- Business logic verification
- TDS calculation rules implementation
- Test validation and debugging
- Git commit organization
- Final code review

### Trade-offs

**Choices Made:**
- SQLite over PostgreSQL (simplicity for demo)
- In-memory testing (fast, isolated)
- Mock-based unit tests (layer independence)
- Gin framework (lightweight, popular)

**Production Considerations:**
- Use PostgreSQL/MySQL for production
- Add authentication/authorization
- Implement rate limiting
- Add logging and monitoring
- Database migrations versioning

## Test Coverage

```bash
$ go test ./... -v
✓ DAO Layer: 8 tests
✓ Service Layer: 20 tests
✓ Handler Layer: 18 tests
Total: 46 tests - ALL PASSING
```

## Project Structure
```
.
├── internal/
│   ├── cmd/main.go          # Entry point
│   ├── dao/                 # Database layer
│   ├── db/                  # Migrations
│   ├── handler/             # HTTP handlers
│   ├── model/               # Data models
│   ├── router/              # Routes
│   └── service/             # Business logic
├── openapi.yaml             # API docs
└── README.md
```

## Example Usage

### Create Employee
```bash
curl -X POST http://localhost:8080/api/v1/employees \
  -H "Content-Type: application/json" \
  -d '{
    "firstName": "Raj",
    "lastName": "Kumar",
    "jobTitle": "Developer",
    "country": "India",
    "salary": 100000
  }'
```

### Calculate Salary with TDS
```bash
curl http://localhost:8080/api/v1/employees/1/salary

# Response:
{
  "employeeId": 1,
  "grossSalary": 100000,
  "tdsRate": 10,
  "tdsAmount": 10000,
  "netSalary": 90000,
  "country": "India"
}
```

## Git History

View the TDD progression:
```bash
git log --oneline --graph
```

Each commit shows the RED → GREEN → REFACTOR cycle!
