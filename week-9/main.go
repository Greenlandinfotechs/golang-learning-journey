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

	"github.com/go-chi/chi/v5"
)

func main() {
	// ── Step 1: Load configuration from environment ───────────────────────
	cfg, err := LoadConfig()
	if err != nil {
		log.Printf("  Config warning: %v", err)
		// Continue — the app can still run without a real NEWS_API_KEY (tests use mocks)
	}

	// ── Step 2: Connect to MySQL ──────────────────────────────────────────
	db, err := OpenMySQL(cfg.MySQLDSN)
	if err != nil {
		log.Printf("  MySQL unavailable: %v — some features will not work", err)
	}

	// ── Step 3: Run migrations ────────────────────────────────────────────
	if db != nil {
		log.Println("Running database migrations...")
		if err := RunMigrations(db); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		log.Println("Migrations complete ✓")
		defer db.Close()
	}

	// ── Step 4: Wire up stores ────────────────────────────────────────────
	var store *MySQLStore
	if db != nil {
		store = NewMySQLStore(db)
	}

	// ── Step 5: Create NewsAPI client ─────────────────────────────────────
	newsClient := NewNewsClient(cfg.NewsAPIKey, cfg.NewsAPIBaseURL)

	// ── Step 6: Build the server ──────────────────────────────────────────
	var server *Server
	if store != nil {
		server = NewServer(store, store, store, newsClient, cfg.JWTSecret)
	} else {
		// Fall back to in-memory mock store so the server still starts
		log.Println("ℹ  Using in-memory mock store — data will not persist")
		mock := &MockStore{}
		server = NewServer(mock, mock, mock, newsClient, cfg.JWTSecret)
	}

	// ── Step 7: Build the chi router (global middleware is wired inside Router()) ──
	r := server.Router()

	// ── Step 8: Print the route map ───────────────────────────────────────
	printRoutes(cfg.Port)

	// ── Step 9: Start the HTTP server with graceful shutdown ──────────────
	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("\n  Shutting down gracefully...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpServer.Shutdown(ctx)
	}()

	log.Printf(" Server running on http://localhost:%s", cfg.Port)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
	log.Println("  Server stopped cleanly")
}

func printRoutes(port string) {
	base := "http://localhost:" + port
	fmt.Println()
	fmt.Println("─────────────────────────────────────────────────────")
	fmt.Println("  News Backend API")
	fmt.Println("─────────────────────────────────────────────────────")
	fmt.Printf("  %-30s %s\n", "API Docs (OpenAPI):", base+"/docs")
	fmt.Printf("  %-30s %s\n", "Health:", base+"/health")
	fmt.Println()
	fmt.Printf("  %-30s %s\n", "POST /auth/register:", base+"/auth/register")
	fmt.Printf("  %-30s %s\n", "POST /auth/login:", base+"/auth/login")
	fmt.Printf("  %-30s %s\n", "GET  /auth/me:", base+"/auth/me")
	fmt.Println()
	fmt.Printf("  %-30s %s\n", "GET  /news/fetch:", base+"/news/fetch?keyword=go")
	fmt.Printf("  %-30s %s\n", "GET  /news:", base+"/news?language=en&page=1")
	fmt.Println()
	fmt.Printf("  %-30s %s\n", "POST /favorites:", base+"/favorites")
	fmt.Printf("  %-30s %s\n", "GET  /favorites:", base+"/favorites?page=1")
	fmt.Printf("  %-30s %s\n", "GET  /favorites/{id}:", base+"/favorites/1")
	fmt.Printf("  %-30s %s\n", "DELETE /favorites/{id}:", base+"/favorites/1")
	fmt.Println("─────────────────────────────────────────────────────")
	fmt.Println()
}

// Ensure chi.Mux satisfies http.Handler (compile-time check)
var _ http.Handler = (*chi.Mux)(nil)
