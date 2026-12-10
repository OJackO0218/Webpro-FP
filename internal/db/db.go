// Package db manages the MySQL 8 connection pool using sqlx.
//
// File: db.go
// Purpose: Open, configure, and verify the MySQL database connection.
// Owner: Nella
// Expected: Tune connection pool settings and add health-check ping helper.
package db

import (
	"context"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

// Connect opens a MySQL connection pool and verifies connectivity with a ping.
// TODO(Nella): Tune pool settings from config and add structured connection logging.
func Connect(ctx context.Context, dsn string) (*sqlx.DB, error) {
	conn, err := sqlx.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open mysql driver: %w", err)
	}

	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(10)
	conn.SetConnMaxLifetime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := conn.PingContext(pingCtx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("database unreachable: %w", err)
	}

	return conn, nil
}
