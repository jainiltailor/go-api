package configs

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"

	// SQL Server driver — blank import registers the "sqlserver" driver
	_ "github.com/denisenkom/go-mssqldb"
)

// NewDB creates and configures a production-ready SQL Server connection pool.
//
// Why sqlx over database/sql?
//   - sqlx.Get/Select scan rows directly into structs using `db:` tags
//   - NamedExec allows :named parameters instead of positional $1
//   - Everything else is identical to standard database/sql
//
// Why a pool?
//   - Opening a DB connection is expensive (~50-100ms for TCP + TLS + auth)
//   - A pool keeps N connections open and reuses them across requests
//   - Without a pool, a high-traffic API would exhaust the DB connection limit
func NewDB(cfg *Config) *sqlx.DB {
	db, err := sqlx.Open("sqlserver", cfg.DSN())
	if err != nil {
		log.Fatalf("Failed to open DB connection: %v", err)
	}

	// ── Connection pool tuning ─────────────────────────────────────────────
	// These defaults work for most APIs. Tune based on your load profile.

	// Max open connections = max concurrent queries hitting SQL Server
	// SQL Server Express: max 32767 connections, but set conservatively
	db.SetMaxOpenConns(25)

	// Idle connections kept open between requests (avoids reconnect latency)
	db.SetMaxIdleConns(10)

	// Close connections older than 1 hour (prevents stale connection issues)
	db.SetConnMaxLifetime(1 * time.Hour)

	// Close idle connections after 30 min
	db.SetConnMaxIdleTime(30 * time.Minute)

	// ── Verify connectivity ────────────────────────────────────────────────
	if err := db.Ping(); err != nil {
		log.Fatalf("Cannot reach SQL Server at %s:%d — %v", cfg.DBHost, cfg.DBPort, err)
	}

	fmt.Printf("✅ Connected to SQL Server: %s:%d/%s\n", cfg.DBHost, cfg.DBPort, cfg.DBName)
	return db
}
