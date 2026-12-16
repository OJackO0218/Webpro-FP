// Package main is the entry point for the CodeRush HTTP server.
//
// File: main.go
// Purpose: Load configuration, connect to MySQL (unless SKIP_DB=true), wire sessions/router,
// and run the HTTP server with graceful shutdown.
// Owner: Nella
// Expected: Wire concrete repositories, services, and handlers once implemented.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/OJackO0218/Webpro-FP/internal/config"
	"github.com/OJackO0218/Webpro-FP/internal/db"
	"github.com/OJackO0218/Webpro-FP/internal/router"
	"github.com/OJackO0218/Webpro-FP/internal/services"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	var conn *sqlx.DB
	if cfg.SkipDB {
		log.Println("WARNING: SKIP_DB=true; starting server without a database connection (frontend development mode)")
	} else {
		conn, err = db.Connect(context.Background(), cfg.DSN())
		if err != nil {
			log.Fatalf("failed to connect to MySQL (%s:%s/%s): %v (set SKIP_DB=true to run without DB)",
				cfg.DBHost, cfg.DBPort, cfg.DBName, err)
		}
		defer func() {
			if err := conn.Close(); err != nil {
				log.Printf("error closing database connection: %v", err)
			}
		}()
		log.Println("connected to MySQL database")
	}

	// Session manager uses scs in-memory store by default so it works without extra schema changes.
	// To persist sessions across restarts, add a `sessions` table migration and plug in scs/mysqlstore.
	sessionManager := scs.New()
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.Cookie.Name = "coderush_session"
	sessionManager.Cookie.HttpOnly = true
	sessionManager.Cookie.SameSite = http.SameSiteLaxMode
	sessionManager.Cookie.Secure = cfg.AppEnv == "production"

	judge0Client := services.NewJudge0Client(services.Judge0Config{
		BaseURL: cfg.Judge0BaseURL,
		Token:   cfg.Judge0Token,
		Timeout: 15 * time.Second,
	})

	engine := router.New(router.Deps{
		DB:             conn,
		SessionManager: sessionManager,
		CodeRunner:     judge0Client,
		WebDir:         "web",
	})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           sessionManager.LoadAndSave(engine),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("CodeRush server listening on http://localhost:%s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced server shutdown: %v", err)
	}
	log.Println("server stopped cleanly")
}
