package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/engineermentor/go-sqlserver-api/configs"
	"github.com/engineermentor/go-sqlserver-api/internal/handlers"
	"github.com/engineermentor/go-sqlserver-api/internal/middleware"
	"github.com/engineermentor/go-sqlserver-api/internal/repository"
	"github.com/engineermentor/go-sqlserver-api/internal/services"
	"github.com/engineermentor/go-sqlserver-api/internal/validator"
)

func main() {
	// ── 1. Load config ────────────────────────────────────────────────────
	cfg := configs.Load()

	// ── 2. Connect to SQL Server ──────────────────────────────────────────
	db := configs.NewDB(cfg)
	defer db.Close()

	// ── 3. Wire dependencies (Dependency Injection by hand) ───────────────
	//
	// Flow: main → repositories → services → handlers
	// Nothing depends on something "above" it — clean layering.

	// Repositories (data layer — talk to DB)
	userRepo    := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)

	// Services (business logic layer)
	authSvc    := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiryHours)
	productSvc := services.NewProductService(productRepo)

	// Shared validator (create once, reuse)
	v := validator.New()

	// Handlers (HTTP layer — talk to services)
	authHandler    := handlers.NewAuthHandler(authSvc, v)
	productHandler := handlers.NewProductHandler(productSvc, v)

	// ── 4. Build router ───────────────────────────────────────────────────
	mux := http.NewServeMux()
	handlers.RegisterRoutes(mux, authHandler, productHandler, cfg.JWTSecret)

	// ── 5. Wrap with middleware chain ─────────────────────────────────────
	// Outermost (first to run) → innermost (last before handler)
	handler := middleware.Chain(
		mux,
		middleware.Recover,   // catch panics — must be outermost
		middleware.CORS,      // set CORS headers on all responses
		middleware.Logger,    // log every request
		middleware.RequestID, // inject trace ID into context
	)

	// ── 6. Configure production-grade HTTP server ─────────────────────────
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,  // max time to read full request
		WriteTimeout: 15 * time.Second,  // max time to write full response
		IdleTimeout:  60 * time.Second,  // keep-alive connection idle timeout
		// In production, also set TLSConfig for HTTPS
	}

	// ── 7. Start server (non-blocking) ────────────────────────────────────
	go func() {
		log.Printf("🚀 Server running at http://localhost:%s", cfg.Port)
		log.Printf("📋 Environment: %s | DB: %s:%d/%s",
			cfg.AppEnv, cfg.DBHost, cfg.DBPort, cfg.DBName)
		log.Println("─────────────────────────────────────────────────────")
		log.Println("📌 Endpoints:")
		log.Printf("   POST   http://localhost:%s/api/v1/auth/register", cfg.Port)
		log.Printf("   POST   http://localhost:%s/api/v1/auth/login", cfg.Port)
		log.Printf("   GET    http://localhost:%s/api/v1/auth/me", cfg.Port)
		log.Printf("   GET    http://localhost:%s/api/v1/products", cfg.Port)
		log.Printf("   GET    http://localhost:%s/api/v1/products/:id", cfg.Port)
		log.Printf("   POST   http://localhost:%s/api/v1/products  [admin]", cfg.Port)
		log.Printf("   PATCH  http://localhost:%s/api/v1/products/:id  [admin]", cfg.Port)
		log.Printf("   DELETE http://localhost:%s/api/v1/products/:id  [admin]", cfg.Port)
		log.Printf("   GET    http://localhost:%s/api/v1/categories", cfg.Port)
		log.Println("─────────────────────────────────────────────────────")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// ── 8. Graceful shutdown ──────────────────────────────────────────────
	// Block here until OS sends SIGINT (Ctrl+C) or SIGTERM (k8s pod stop)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("\n⏳ Shutting down server gracefully...")

	// Give in-flight requests up to 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}

	log.Println("✅ Server shut down cleanly")
}
