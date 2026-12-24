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
	// ── Step 1: Load HTML templates from disk ─────────────────────────────
	// os.ReadFile is used inside LoadTemplates (file/os package requirement).
	templates, err := LoadTemplates("templates")
	if err != nil {
		log.Fatalf("Failed to load templates: %v", err)
	}

	// ── Step 2: Connect to MongoDB (or fall back to MemoryStore) ──────────
	// We read the MongoDB connection URI from an environment variable.
	// This is best practice — never hard-code credentials in source code.
	var store TaskStore

	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	// Attempt MongoDB connection with a short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// ─────────────────────────────────────────────────────────────────────
	// TO ACTIVATE MONGODB:
	//   1. Ensure go.mongodb.org/mongo-driver is installed:
	//        go get go.mongodb.org/mongo-driver/mongo
	//   2. Remove the //go:build ignore tag from mongo_store.go
	//   3. Uncomment the block below and remove the MemoryStore fallback
	// ─────────────────────────────────────────────────────────────────────

	mongoStore, err := NewMongoStore(ctx, mongoURI, "tododb", "tasks")
	if err != nil {
		log.Printf("⚠️  MongoDB unavailable (%v) — falling back to in-memory store", err)
		store = NewMemoryStore()
	} else {
		store = mongoStore
		log.Printf("✅  Connected to MongoDB at %s", mongoURI)
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			mongoStore.Close(shutdownCtx)
		}()
	}

	// Seed demo tasks so the UI isn't empty on first run
	seedDemoData(store)

	// ── Step 3: Build the chi router with all routes ──────────────────────
	server := NewServer(store, templates)
	r := server.Router()

	// ── Step 4: Start the HTTP server ─────────────────────────────────────
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port

	// Print the route map so it's visible on startup
	printRoutes(r, addr)

	// Wrap in http.Server so we can do graceful shutdown
	httpServer := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ── Graceful shutdown ─────────────────────────────────────────────────
	// Listen for CTRL+C or kill signal in a goroutine.
	// When received, give in-flight requests 10 seconds to finish.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("\n⏳  Shutting down server gracefully...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Printf("🚀  Server started on http://localhost%s", addr)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
	log.Println("✅  Server stopped cleanly.")
}

// seedDemoData adds a few tasks so the UI looks meaningful on first run.
func seedDemoData(store TaskStore) {
	ctx := context.Background()
	store.Create(ctx, "Buy groceries", "Rice, beans, tomatoes, bread", PriorityHigh)
	store.Create(ctx, "Pay electricity bill", "", PriorityMedium)
	store.Create(ctx, "Read Go documentation", "Focus on chi router + mongo", PriorityLow)
	store.Create(ctx, "Submit Week 6 task", "Push to GitHub repo", PriorityHigh)
	// Mark one task done so both states are visible immediately
	tasks, _ := store.List(ctx, "all")
	if len(tasks) >= 2 {
		store.Complete(ctx, tasks[1].ID)
	}
}

// printRoutes prints the active URL map to the terminal on startup.
func printRoutes(r *chi.Mux, addr string) {
	base := "http://localhost" + addr
	fmt.Println()
	fmt.Println("─────────────────────────────────────────────")
	fmt.Println("  TODO App")
	fmt.Println("─────────────────────────────────────────────")
	fmt.Printf("  %-22s %s\n", "Task list:", base+"/")
	fmt.Printf("  %-22s %s\n", "Task detail:", base+"/task/{id}")
	fmt.Printf("  %-22s %s\n", "JSON API:", base+"/api/tasks")
	fmt.Printf("  %-22s %s\n", "Export JSON:", base+"/api/export")
	fmt.Println("─────────────────────────────────────────────")
	fmt.Println()
}
