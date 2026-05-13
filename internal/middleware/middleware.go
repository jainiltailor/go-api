package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/engineermentor/go-sqlserver-api/internal/utils"
)

// MiddlewareFunc is the standard middleware signature.
type MiddlewareFunc func(http.Handler) http.Handler

// Chain wraps the handler with middlewares outermost-first.
// Chain(mux, A, B, C) → A(B(C(mux)))
// Request flow: A → B → C → mux
func Chain(h http.Handler, mws ...MiddlewareFunc) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// ─────────────────────────────────────────────────────────────────────────────
// RequestID — inject a unique trace ID into every request
// ─────────────────────────────────────────────────────────────────────────────

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = fmt.Sprintf("%d", time.Now().UnixNano())
		}
		ctx := context.WithValue(r.Context(), utils.RequestIDKey, id)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Logger — structured request/response logging
// ─────────────────────────────────────────────────────────────────────────────

type responseWriter struct {
	http.ResponseWriter
	status int
	size   int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.size += n
	return n, err
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rw, r)

		duration := time.Since(start)
		reqID := utils.GetRequestID(r)

		// Structured log — in production pipe this to ELK / Datadog / CloudWatch
		log.Printf(
			"[%s] %s %s → %d (%dB) in %s | ip=%s agent=%s",
			reqID,
			r.Method,
			r.URL.Path,
			rw.status,
			rw.size,
			duration.Round(time.Millisecond),
			r.RemoteAddr,
			r.UserAgent(),
		)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// CORS — Cross-Origin Resource Sharing
// ─────────────────────────────────────────────────────────────────────────────

func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// In production, replace * with specific origins:
		// "https://yourfrontend.com"
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
		w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
		w.Header().Set("Access-Control-Max-Age", "86400") // 24h preflight cache

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Recover — panic → 500, never crash the server
// ─────────────────────────────────────────────────────────────────────────────

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC [%s] %s %s: %v\n%s",
					utils.GetRequestID(r), r.Method, r.URL.Path, err, debug.Stack())
				utils.WriteError(w, http.StatusInternalServerError,
					"INTERNAL_ERROR", "An unexpected error occurred")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Auth — JWT Bearer token validation
// ─────────────────────────────────────────────────────────────────────────────

// NewAuth returns a middleware that validates JWT tokens on protected routes.
// jwtSecret must match the secret used when signing tokens.
func NewAuth(jwtSecret string) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from "Authorization: Bearer <token>"
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				utils.WriteError(w, http.StatusUnauthorized,
					"UNAUTHORIZED", "Authorization header is required")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				utils.WriteError(w, http.StatusUnauthorized,
					"UNAUTHORIZED", "Authorization header must be: Bearer <token>")
				return
			}

			tokenStr := parts[1]

			// Parse and validate the JWT
			token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
				// Ensure signing method is HMAC (prevents "alg:none" attacks)
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return []byte(jwtSecret), nil
			})

			if err != nil || !token.Valid {
				utils.WriteError(w, http.StatusUnauthorized,
					"INVALID_TOKEN", "Token is invalid or expired")
				return
			}

			// Extract claims and inject into context
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				utils.WriteError(w, http.StatusUnauthorized,
					"INVALID_TOKEN", "Could not parse token claims")
				return
			}

			userID := int(claims["user_id"].(float64))
			email := claims["email"].(string)
			role := claims["role"].(string)

			ctx := r.Context()
			ctx = context.WithValue(ctx, utils.UserIDKey, userID)
			ctx = context.WithValue(ctx, utils.UserEmailKey, email)
			ctx = context.WithValue(ctx, utils.UserRoleKey, role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// AdminOnly — role-based access control (requires Auth middleware first)
// ─────────────────────────────────────────────────────────────────────────────

// AdminOnly blocks non-admin users. MUST be used AFTER Auth middleware.
func AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role := utils.GetUserRole(r)
		if role != "admin" {
			utils.WriteError(w, http.StatusForbidden,
				"FORBIDDEN", "Admin access required")
			return
		}
		next.ServeHTTP(w, r)
	})
}
