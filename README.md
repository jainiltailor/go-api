# Go REST API — SQL Server

Production-grade REST API in Go using SQL Server, JWT authentication, and clean layered architecture.

## Stack
- **Go 1.22** — net/http (no framework)
- **SQL Server 2022** — via `go-mssqldb` + `sqlx`
- **JWT** — `golang-jwt/jwt/v5`
- **bcrypt** — `golang.org/x/crypto`
- **Validator** — `go-playground/validator`

## Quick Start

### Option A: With Docker (recommended)
```bash
# 1. Clone and enter the project
git clone <repo> && cd go-sqlserver-api

# 2. Start SQL Server + API together
docker-compose up --build

# 3. Run migrations (first time only)
docker exec sqlserver /opt/mssql-tools/bin/sqlcmd \
  -S localhost -U sa -P 'YourStrong@Passw0rd' \
  -Q "CREATE DATABASE ProductsDB"

docker exec -i sqlserver /opt/mssql-tools/bin/sqlcmd \
  -S localhost -U sa -P 'YourStrong@Passw0rd' \
  -d ProductsDB \
  -i /migrations/001_initial_schema.sql
```

### Option B: Local Development
```bash
# 1. Copy env file
cp .env.example .env
# Edit .env with your SQL Server credentials

# 2. Create database (connect to your SQL Server and run):
# CREATE DATABASE ProductsDB;

# 3. Run migrations
sqlcmd -S localhost -U sa -P YourPass -d ProductsDB \
       -i migrations/001_initial_schema.sql

# 4. Install dependencies
go mod download

# 5. Run
go run ./cmd/server
```

---

## API Reference

Base URL: `http://localhost:8080`

### Auth

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/auth/register` | None | Register new user |
| POST | `/api/v1/auth/login` | None | Login, get JWT |
| GET | `/api/v1/auth/me` | Bearer | Get current user |

### Products

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/v1/products` | None | List products (paginated) |
| GET | `/api/v1/products/{id}` | None | Get product by ID |
| POST | `/api/v1/products` | Admin | Create product |
| PATCH | `/api/v1/products/{id}` | Admin | Partial update |
| DELETE | `/api/v1/products/{id}` | Admin | Soft delete |
| GET | `/api/v1/categories` | None | List categories |

### List Products — Query Parameters

```
?search=keyboard          Full-text search on name/SKU
?category_id=1            Filter by category
?min_price=10             Minimum price
?max_price=500            Maximum price
?in_stock=true            Only products with stock > 0
?page=1                   Page number (default: 1)
?limit=10                 Per page (default: 10, max: 100)
?sort_by=price            Sort field: name|price|stock|created_at
?sort_order=asc           Sort direction: asc|desc
```

---

## Example Requests

### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"secret123"}'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"secret123"}'
```

### Create Product (Admin JWT required)
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "name": "Mechanical Keyboard",
    "description": "Cherry MX Red switches",
    "price": 129.99,
    "stock": 50,
    "sku": "KB-MX-RED-001",
    "category_id": 1
  }'
```

### Update Product (partial)
```bash
curl -X PATCH http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{"price": 99.99, "stock": 75}'
```

### List with filters
```bash
curl "http://localhost:8080/api/v1/products?category_id=1&min_price=50&sort_by=price&sort_order=asc&page=1&limit=5"
```

---

## Response Format

### Success
```json
{
  "status": "success",
  "message": "Products retrieved successfully",
  "data": [...],
  "meta": {
    "request_id": "1234567890",
    "page": 1,
    "limit": 10,
    "total_count": 42,
    "total_pages": 5,
    "has_next_page": true
  }
}
```

### Error
```json
{
  "status": "error",
  "code": "VALIDATION_ERROR",
  "message": "One or more fields failed validation",
  "errors": {
    "name": "name is required",
    "price": "price must be at least 0"
  }
}
```

---

## Project Structure

```
go-sqlserver-api/
├── cmd/server/main.go          Entry point — wires everything together
├── configs/
│   ├── config.go               Env var loading + DSN builder
│   └── database.go             SQL Server connection pool
├── internal/
│   ├── models/                 Domain structs + request/response types
│   ├── validator/              Input validation wrapper
│   ├── utils/                  JSON writers + pagination helpers
│   ├── middleware/             Chain, Logger, CORS, Auth, AdminOnly, Recover
│   ├── repository/             SQL queries (data layer)
│   │   ├── user_repository.go
│   │   └── product_repository.go
│   ├── services/               Business logic (domain layer)
│   │   ├── auth_service.go
│   │   └── product_service.go
│   └── handlers/               HTTP handlers + router (presentation layer)
│       ├── router.go
│       ├── auth_handler.go
│       └── product_handler.go
├── migrations/
│   └── 001_initial_schema.sql  DB schema (users, categories, products)
├── scripts/
│   └── init-db.sh              Docker DB init helper
├── .github/workflows/ci.yml    GitHub Actions CI
├── Dockerfile                  Multi-stage production build
├── docker-compose.yml          SQL Server + API
└── .env.example                Environment variable template
```

## Make an admin user

After registering, promote a user to admin directly in SQL Server:
```sql
UPDATE users SET role = 'admin' WHERE email = 'john@example.com';
```
