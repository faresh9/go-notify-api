package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/faresh9/go-notify-api/internal/config"
	"github.com/faresh9/go-notify-api/internal/database"
	"github.com/faresh9/go-notify-api/internal/handlers"
	"github.com/faresh9/go-notify-api/internal/middleware"
	"github.com/faresh9/go-notify-api/internal/provider"
	"github.com/faresh9/go-notify-api/internal/service"
	"github.com/faresh9/go-notify-api/internal/store"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer db.Close()

	migrateCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	err = database.Migrate(migrateCtx, db)
	cancel()
	if err != nil {
		log.Fatalf("migrate: %v", err)
	}

	userStore := store.NewPostgresUserStore(db)
	notifStore := store.NewPostgresNotificationStore(db)
	ntfyProvider := provider.NewNtfyProvider(cfg.NtfyBaseURL, cfg.NtfyTopic)
	notifService := &service.NotificationService{Store: notifStore, Provider: ntfyProvider}

	userHandler := &handlers.UserHandler{Store: userStore}
	notifHandler := &handlers.NotificationHandler{Service: notifService, Store: notifStore}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handlers.Health)
	mux.HandleFunc("POST /users", userHandler.Create)
	mux.HandleFunc("GET /users/{id}", userHandler.GetByID)
	mux.HandleFunc("GET /users/{id}/notifications", notifHandler.ListByUser)
	mux.HandleFunc("POST /notifications", notifHandler.Create)
	mux.HandleFunc("GET /notifications/{id}", notifHandler.GetByID)
	mux.HandleFunc("PATCH /notifications/{id}/read", notifHandler.MarkRead)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      middleware.Logging(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown error: %v", err)
	}
	log.Println("server stopped gracefully")
}
