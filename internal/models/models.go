package models

import "time"

// ─────────────────────────────────────────────────────────────────────────────
// API Envelope — every response has this shape
// ─────────────────────────────────────────────────────────────────────────────

type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type APIError struct {
	Status  string            `json:"status"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors,omitempty"` // field-level validation errors
}

type Meta struct {
	RequestID   string `json:"request_id,omitempty"`
	Page        int    `json:"page,omitempty"`
	Limit       int    `json:"limit,omitempty"`
	TotalCount  int    `json:"total_count,omitempty"`
	TotalPages  int    `json:"total_pages,omitempty"`
	HasNextPage bool   `json:"has_next_page"`
}

// ─────────────────────────────────────────────────────────────────────────────
// User — authentication domain
// ─────────────────────────────────────────────────────────────────────────────

// User maps to the `users` table.
// `db:` tags tell sqlx which column maps to which field.
// `json:"-"` on Password ensures the hash NEVER appears in any API response.
type User struct {
	ID        int       `db:"id"         json:"id"`
	Name      string    `db:"name"       json:"name"`
	Email     string    `db:"email"      json:"email"`
	Password  string    `db:"password"   json:"-"`          // NEVER serialize
	Role      string    `db:"role"       json:"role"`
	IsActive  bool      `db:"is_active"  json:"is_active"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type RegisterRequest struct {
	Name     string `json:"name"     validate:"required,min=2,max=100"`
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      *User     `json:"user"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Category
// ─────────────────────────────────────────────────────────────────────────────

type Category struct {
	ID          int       `db:"id"          json:"id"`
	Name        string    `db:"name"        json:"name"`
	Slug        string    `db:"slug"        json:"slug"`
	Description *string   `db:"description" json:"description"`
	CreatedAt   time.Time `db:"created_at"  json:"created_at"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Product
// ─────────────────────────────────────────────────────────────────────────────

// Product maps to the `products` table.
// CategoryName is populated via a JOIN — not a column in products table.
type Product struct {
	ID           int       `db:"id"            json:"id"`
	Name         string    `db:"name"          json:"name"`
	Description  *string   `db:"description"   json:"description"`
	Price        float64   `db:"price"         json:"price"`
	Stock        int       `db:"stock"         json:"stock"`
	SKU          string    `db:"sku"           json:"sku"`
	CategoryID   int       `db:"category_id"   json:"category_id"`
	CategoryName string    `db:"category_name" json:"category_name"` // from JOIN
	IsActive     bool      `db:"is_active"     json:"is_active"`
	CreatedAt    time.Time `db:"created_at"    json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"    json:"updated_at"`
}

type CreateProductRequest struct {
	Name        string  `json:"name"        validate:"required,min=2,max=200"`
	Description string  `json:"description" validate:"max=5000"`
	Price       float64 `json:"price"       validate:"required,min=0"`
	Stock       int     `json:"stock"       validate:"min=0"`
	SKU         string  `json:"sku"         validate:"required,min=2,max=100"`
	CategoryID  int     `json:"category_id" validate:"required,min=1"`
}

type UpdateProductRequest struct {
	Name        *string  `json:"name"        validate:"omitempty,min=2,max=200"`
	Description *string  `json:"description" validate:"omitempty,max=5000"`
	Price       *float64 `json:"price"       validate:"omitempty,min=0"`
	Stock       *int     `json:"stock"       validate:"omitempty,min=0"`
	SKU         *string  `json:"sku"         validate:"omitempty,min=2,max=100"`
	CategoryID  *int     `json:"category_id" validate:"omitempty,min=1"`
	IsActive    *bool    `json:"is_active"`
}

// ProductFilter holds query parameters for listing products.
type ProductFilter struct {
	Search     string
	CategoryID int
	MinPrice   float64
	MaxPrice   float64
	InStock    bool
	Page       int
	Limit      int
	SortBy     string // "name" | "price" | "created_at"
	SortOrder  string // "asc" | "desc"
}

// ─────────────────────────────────────────────────────────────────────────────
// JWT Claims
// ─────────────────────────────────────────────────────────────────────────────

// Claims is embedded in the JWT token payload.
// Standard claims (exp, iat) come from jwt.RegisteredClaims.
type Claims struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	// jwt.RegisteredClaims added via embedding in auth service
}
