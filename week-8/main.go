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
	"go.uber.org/zap"
)

func main() {
	if err := loadDotEnv(".env"); err != nil {
		log.Printf("Could not load .env file: %v", err)
	}

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// ── Step 1: Load HTML templates from disk ─────────────────────────────
	// os.ReadFile is used inside LoadTemplates — file/os package requirement.
	// Fail fast at startup if templates have errors — better than failing
	// on the first user request.
	templatesDir := "templates"
	if _, err := os.Stat(templatesDir); os.IsNotExist(err) {
		if _, err := os.Stat("templates copy"); err == nil {
			templatesDir = "templates copy"
		} else {
			log.Fatalf("Failed to load templates: %v", err)
		}
	}

	templates, err := LoadTemplates(templatesDir)
	if err != nil {
		log.Fatalf("Failed to load templates: %v", err)
	}

	// ── Step 2: Connect to PostgreSQL (or fall back to MemoryStore) ───────
	// Prefer DATABASE_URL when provided. Otherwise, build a DSN from the
	// POSTGRES_* environment variables or a local development default.
	var store TaskStore

	dsn := resolveDSN()
	if os.Getenv("DATABASE_URL") == "" {
		log.Println("No DATABASE_URL set; using local PostgreSQL defaults")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pgStore, err := NewPostgresStore(ctx, dsn)
	if err != nil {
		// Graceful degradation: if PostgreSQL isn't available, fall back to
		// MemoryStore so the application still starts and can be tested.
		log.Printf(" PostgreSQL unavailable (%v)", err)
		log.Println(" Falling back to in-memory store — data will not persist")
		store = NewMemoryStore()
	} else {
		store = pgStore
		log.Println(" Connected to PostgreSQL")
		// Register PostgreSQL cleanup for graceful shutdown
		defer pgStore.Close()
	}

	// Seed a few demo tasks so the UI is not empty on first launch
	seedDemoData(store)

	// ── Step 3: Build the chi router ──────────────────────────────────────
	var authStore AuthStore = NewMemoryAuthStore()
	if pgStore, ok := store.(*PostgresStore); ok {
		authStore, err = NewPostgresAuthStore(ctx, pgStore.db)
		if err != nil {
			log.Printf("PostgreSQL auth setup failed: %v", err)
		} else {
			log.Println(" Auth persistence enabled in PostgreSQL")
		}
	}
	server := NewServerWithAuth(store, templates, authStore)
	server.logger = logger
	r := server.Router()

	// ── Step 4: Configure and start the HTTP server ───────────────────────
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	printRoutes(r, ":"+port)
	logger.Info("starting server", zap.String("port", port))

	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ── Graceful shutdown ─────────────────────────────────────────────────
	// Listen for CTRL+C or kill signal — give in-flight requests time to finish
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("\n  Shutting down gracefully...")
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpServer.Shutdown(shutCtx)
	}()

	log.Printf(" Server started on http://localhost:%s", port)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
	log.Println(" Server stopped cleanly")
}

func resolveDSN() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}

	host := getenvOrDefault("POSTGRES_HOST", "localhost")
	port := getenvOrDefault("POSTGRES_PORT", "5432")
	user := getenvOrDefault("POSTGRES_USER", "postgres")
	password := getenvOrDefault("POSTGRES_PASSWORD", "54321")
	dbName := getenvOrDefault("POSTGRES_DB", "postgres")
	sslMode := getenvOrDefault("POSTGRES_SSLMODE", "disable")

	if password == "" {
		return fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s", host, port, user, dbName, sslMode)
	}

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", host, port, user, password, dbName, sslMode)
}

func getenvOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// seedDemoData inserts a few tasks so the UI looks populated on first run.
func seedDemoData(store TaskStore) {
	ctx := context.Background()
	username := "demo"
	store.Create(ctx, username, "Buy groceries", "Rice, beans, tomatoes", PriorityHigh)
	store.Create(ctx, username, "Pay electricity bill", "", PriorityMedium)
	store.Create(ctx, username, "Read Go documentation", "Focus on database/sql", PriorityLow)
	store.Create(ctx, username, "Submit Week 7 task", "Push to GitHub repo", PriorityHigh)

	// Mark one task done so both states show immediately
	tasks, _ := store.List(ctx, username, "all")
	if len(tasks) >= 2 {
		store.Complete(ctx, username, tasks[1].ID)
	}
}

// printRoutes prints the active URL map at startup.
func printRoutes(r *chi.Mux, addr string) {
	base := "http://localhost" + addr
	fmt.Println()
	fmt.Println("─────────────────────────────────────────────")
	fmt.Println("  TODO App — PostgreSQL Edition")
	fmt.Println("─────────────────────────────────────────────")
	fmt.Printf("  %-24s %s\n", "Task list:", base+"/")
	fmt.Printf("  %-24s %s\n", "Task detail:", base+"/task/{id}")
	fmt.Printf("  %-24s %s\n", "JSON API:", base+"/api/tasks")
	fmt.Printf("  %-24s %s\n", "Export JSON:", base+"/api/export")
	fmt.Println("─────────────────────────────────────────────")
	fmt.Println()
}
