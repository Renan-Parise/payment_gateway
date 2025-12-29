package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"payment_gateway/internal/container"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	cfg := container.Load(Environment())

	log.Printf("Starting %s in %s mode", cfg.App.Name, cfg.App.Environment)

	c := container.NewWithConfiguration(cfg)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	r.Route("/api", func(api chi.Router) {
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server := &http.Server{
		Addr:    cfg.Server.Address(),
		Handler: r,
	}

	go func() {
		log.Printf("Starting server on %s", cfg.Server.Address())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	time.Sleep(100 * time.Millisecond)

	c.StartServices(ctx)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down...")
	c.StopServices()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}

func Environment() string {
	_ = godotenv.Load(".env")

	environment := os.Getenv("ENVIRONMENT")
	if environment == "" {
		log.Fatalf("ENVIRONMENT variable is not set")
	}
	if environment != "development" && environment != "staging" && environment != "production" {
		log.Fatalf("ENVIRONMENT variable must be one of: development, staging, production")
	}
	return environment
}
