package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/engineermentor/go-sqlserver-api/internal/models"
	"github.com/engineermentor/go-sqlserver-api/internal/services"
	"github.com/engineermentor/go-sqlserver-api/internal/utils"
	"github.com/engineermentor/go-sqlserver-api/internal/validator"
)

// AuthHandler handles user registration and login.
type AuthHandler struct {
	authSvc *services.AuthService
	validate *validator.Validator
}

func NewAuthHandler(authSvc *services.AuthService, v *validator.Validator) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, validate: v}
}

// Register  POST /api/v1/auth/register
//
// Request body:
//
//	{ "name": "John", "email": "john@example.com", "password": "secret123" }
//
// Response 201:
//
//	{ "status": "success", "data": { "token": "...", "user": {...} } }
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Request body is not valid JSON")
		return
	}

	if errs := h.validate.Validate(req); errs != nil {
		utils.WriteValidationError(w, errs)
		return
	}

	resp, err := h.authSvc.Register(&req)
	if err != nil {
		if errors.Is(err, services.ErrEmailAlreadyExists) {
			utils.WriteError(w, http.StatusConflict, "EMAIL_EXISTS", err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "REGISTER_FAILED", "Registration failed")
		return
	}

	utils.WriteSuccess(w, http.StatusCreated, "Registration successful", resp, &models.Meta{
		RequestID: utils.GetRequestID(r),
	})
}

// Login  POST /api/v1/auth/login
//
// Request body:
//
//	{ "email": "john@example.com", "password": "secret123" }
//
// Response 200:
//
//	{ "status": "success", "data": { "token": "...", "expires_at": "...", "user": {...} } }
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Request body is not valid JSON")
		return
	}

	if errs := h.validate.Validate(req); errs != nil {
		utils.WriteValidationError(w, errs)
		return
	}

	resp, err := h.authSvc.Login(&req)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			// Always return 401 — never tell the user which field was wrong
			utils.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error())
			return
		}
		if errors.Is(err, services.ErrAccountDeactivated) {
			utils.WriteError(w, http.StatusForbidden, "ACCOUNT_DEACTIVATED", err.Error())
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "LOGIN_FAILED", "Login failed")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Login successful", resp, &models.Meta{
		RequestID: utils.GetRequestID(r),
	})
}

// Me  GET /api/v1/auth/me  (protected)
// Returns the currently authenticated user's info from JWT context.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserID(r)
	// In production, you'd re-fetch the user from DB to get fresh data
	utils.WriteSuccess(w, http.StatusOK, "User profile", map[string]interface{}{
		"user_id": userID,
		"email":   r.Context().Value(utils.UserEmailKey),
		"role":    utils.GetUserRole(r),
	}, &models.Meta{RequestID: utils.GetRequestID(r)})
}
