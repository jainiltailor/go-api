package handlers

import (
	"net/http"
	"time"

	"github.com/engineermentor/go-sqlserver-api/internal/middleware"
	"github.com/engineermentor/go-sqlserver-api/internal/models"
	"github.com/engineermentor/go-sqlserver-api/internal/utils"
)

// RegisterRoutes wires all routes onto the mux.
//
// Route structure:
//   Public (no auth):
//     POST /api/v1/auth/register
//     POST /api/v1/auth/login
//     GET  /api/v1/products
//     GET  /api/v1/products/{id}
//     GET  /api/v1/categories
//     GET  /health
//
//   Protected (JWT required):
//     GET  /api/v1/auth/me
//
//   Admin only (JWT + role=admin):
//     POST   /api/v1/products
//     PATCH  /api/v1/products/{id}
//     DELETE /api/v1/products/{id}
func RegisterRoutes(
	mux *http.ServeMux,
	authHandler *AuthHandler,
	productHandler *ProductHandler,
	jwtSecret string,
) {
	authMiddleware := middleware.NewAuth(jwtSecret)

	// ── Health / Readiness ─────────────────────────────────────────────────
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /ready", readyHandler)

	// ── Auth — Public ──────────────────────────────────────────────────────
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)

	// ── Auth — Protected ───────────────────────────────────────────────────
	mux.Handle("GET /api/v1/auth/me",
		authMiddleware(http.HandlerFunc(authHandler.Me)))

	// ── Products — Public reads ────────────────────────────────────────────
	mux.HandleFunc("GET /api/v1/products", productHandler.List)
	mux.HandleFunc("GET /api/v1/products/{id}", productHandler.GetByID)
	mux.HandleFunc("GET /api/v1/categories", productHandler.ListCategories)

	// ── Products — Admin writes ────────────────────────────────────────────
	// Double middleware: JWT auth first, then admin role check
	adminChain := func(h http.HandlerFunc) http.Handler {
		return authMiddleware(middleware.AdminOnly(h))
	}

	mux.Handle("POST /api/v1/products",
		adminChain(productHandler.Create))
	mux.Handle("PATCH /api/v1/products/{id}",
		adminChain(productHandler.Update))
	mux.Handle("DELETE /api/v1/products/{id}",
		adminChain(productHandler.Delete))

	// ── Catch-all: structured 404 ──────────────────────────────────────────
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		utils.WriteError(w, http.StatusNotFound, "NOT_FOUND",
			"The requested endpoint does not exist. Check the URL and HTTP method.")
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Health endpoints — used by Docker, k8s liveness/readiness probes
// ─────────────────────────────────────────────────────────────────────────────

func healthHandler(w http.ResponseWriter, r *http.Request) {
	utils.WriteSuccess(w, http.StatusOK, "Server is healthy", models.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Version:   "1.0.0",
	}, nil)
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	// In production: check DB ping, Redis ping, external service health
	utils.WriteSuccess(w, http.StatusOK, "Server is ready", map[string]string{
		"database": "ok",
		"status":   "ready",
	}, nil)
}
