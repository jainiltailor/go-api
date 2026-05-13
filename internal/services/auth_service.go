package services

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/engineermentor/go-sqlserver-api/internal/models"
	"github.com/engineermentor/go-sqlserver-api/internal/repository"
)

// AuthService handles registration, login, and JWT token operations.
// It orchestrates the repository (data) and crypto (passwords/tokens).
type AuthService struct {
	userRepo       *repository.UserRepository
	jwtSecret      []byte
	jwtExpiryHours int
}

func NewAuthService(
	userRepo *repository.UserRepository,
	jwtSecret string,
	jwtExpiryHours int,
) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		jwtSecret:      []byte(jwtSecret),
		jwtExpiryHours: jwtExpiryHours,
	}
}

// Register creates a new user account.
// Returns the created user (without password) and a JWT token.
func (s *AuthService) Register(req *models.RegisterRequest) (*models.LoginResponse, error) {
	// 1. Check for duplicate email
	exists, err := s.userRepo.EmailExists(req.Email)
	if err != nil {
		return nil, fmt.Errorf("AuthService.Register: %w", err)
	}
	if exists {
		return nil, ErrEmailAlreadyExists
	}

	// 2. Hash the password with bcrypt (cost=12 is production-standard)
	// bcrypt automatically salts the password — no need to manage salts manually
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("AuthService.Register hash: %w", err)
	}

	// 3. Create user in database
	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashed),
		Role:     "user", // default role
	}

	created, err := s.userRepo.Create(user)
	if err != nil {
		return nil, fmt.Errorf("AuthService.Register create: %w", err)
	}

	// 4. Issue JWT token
	token, expiresAt, err := s.signToken(created)
	if err != nil {
		return nil, fmt.Errorf("AuthService.Register token: %w", err)
	}

	return &models.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      created,
	}, nil
}

// Login validates credentials and returns a JWT token.
func (s *AuthService) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	// 1. Find user by email
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("AuthService.Login: %w", err)
	}

	// 2. Use constant-time comparison to prevent timing attacks.
	//    Return the SAME generic error whether email or password is wrong —
	//    this prevents user enumeration (attackers can't tell which is wrong).
	if user == nil {
		// Dummy compare to make timing consistent even for non-existent email
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$12$fake"), []byte(req.Password))
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, ErrAccountDeactivated
	}

	// 3. Issue JWT
	token, expiresAt, err := s.signToken(user)
	if err != nil {
		return nil, fmt.Errorf("AuthService.Login token: %w", err)
	}

	return &models.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user,
	}, nil
}

// signToken creates and signs a JWT with user claims.
func (s *AuthService) signToken(user *models.User) (string, time.Time, error) {
	expiresAt := time.Now().Add(time.Duration(s.jwtExpiryHours) * time.Hour)

	// jwt.MapClaims is a map — we include both custom and standard claims
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     expiresAt.Unix(),  // Standard: expiry
		"iat":     time.Now().Unix(), // Standard: issued at
		"iss":     "go-sqlserver-api", // Standard: issuer
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", time.Time{}, err
	}

	return signed, expiresAt, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Sentinel errors — typed errors that handlers can check against
// ─────────────────────────────────────────────────────────────────────────────

var (
	ErrEmailAlreadyExists = fmt.Errorf("email is already registered")
	ErrInvalidCredentials = fmt.Errorf("invalid email or password")
	ErrAccountDeactivated = fmt.Errorf("account is deactivated")
)
