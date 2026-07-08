package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dipdaiict/students-api/internal/config"
	"github.com/dipdaiict/students-api/internal/http/handlers/student"
)

func main() {
	// load config
	cfg := config.MustLoad()
	// slog.Info("config loaded", slog.Any("config", cfg))

	// database setup

	// setup router
	router := http.NewServeMux()
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome to Students API!"))
	})
	router.HandleFunc("GET /api/student/healthz", student.Health())
	router.HandleFunc("POST /api/student", student.Create())

	// setup server
	server := &http.Server{
		Addr:    cfg.HttpServer.Addr,
		Handler: router,
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	// start server
	go func() {
		slog.Info("server started", slog.String("addr", cfg.HttpServer.Addr))

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("failed to start server", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	// wait for interrupt signal
	<-done

	slog.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
		os.Exit(1)
	}

	slog.Info("server stopped")
}
