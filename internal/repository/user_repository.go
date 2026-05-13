package repository

import (
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/engineermentor/go-sqlserver-api/internal/models"
)

// UserRepository handles all database operations for the users table.
// It only knows about SQL — no business logic lives here.
type UserRepository struct {
	db *sqlx.DB
}

// NewUserRepository creates a UserRepository with the shared DB pool.
func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts a new user and returns the created record with its new ID.
func (r *UserRepository) Create(user *models.User) (*models.User, error) {
	// SQL Server uses SCOPE_IDENTITY() or OUTPUT INSERTED to get the new ID.
	// We use OUTPUT INSERTED.id which is safer in trigger scenarios.
	query := `
		INSERT INTO users (name, email, password, role)
		OUTPUT INSERTED.id, INSERTED.name, INSERTED.email,
		       INSERTED.password, INSERTED.role, INSERTED.is_active,
		       INSERTED.created_at, INSERTED.updated_at
		VALUES (@name, @email, @password, @role)
	`

	var created models.User
	err := r.db.QueryRowx(query,
		sql.Named("name", user.Name),
		sql.Named("email", user.Email),
		sql.Named("password", user.Password),
		sql.Named("role", user.Role),
	).StructScan(&created)

	if err != nil {
		return nil, fmt.Errorf("UserRepository.Create: %w", err)
	}
	return &created, nil
}

// GetByEmail fetches a user by email. Returns nil, nil if not found.
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	query := `
		SELECT id, name, email, password, role, is_active, created_at, updated_at
		FROM   users
		WHERE  email = @email
	`

	var user models.User
	err := r.db.QueryRowx(query, sql.Named("email", email)).StructScan(&user)
	if err == sql.ErrNoRows {
		return nil, nil // Not found — not an error
	}
	if err != nil {
		return nil, fmt.Errorf("UserRepository.GetByEmail: %w", err)
	}
	return &user, nil
}

// GetByID fetches a user by primary key.
func (r *UserRepository) GetByID(id int) (*models.User, error) {
	query := `
		SELECT id, name, email, password, role, is_active, created_at, updated_at
		FROM   users
		WHERE  id = @id
	`

	var user models.User
	err := r.db.QueryRowx(query, sql.Named("id", id)).StructScan(&user)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("UserRepository.GetByID: %w", err)
	}
	return &user, nil
}

// EmailExists checks if an email is already registered (for duplicate detection).
func (r *UserRepository) EmailExists(email string) (bool, error) {
	var count int
	err := r.db.QueryRowx(
		`SELECT COUNT(1) FROM users WHERE email = @email`,
		sql.Named("email", email),
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("UserRepository.EmailExists: %w", err)
	}
	return count > 0, nil
}
