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
	"github.com/dipdaiict/students-api/internal/storage/sqlite"
)

func main() {
	// load config
	cfg := config.MustLoad()
	// slog.Info("config loaded", slog.Any("config", cfg))

	// database setup
	storage, err := sqlite.New(cfg)
	if err != nil {
		slog.Error("failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer storage.Db.Close()

	slog.Info("storage initialised", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	// setup router
	router := http.NewServeMux()
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome to Students API!"))
	})
	router.HandleFunc("GET /api/student/healthz", student.Health())
	router.HandleFunc("POST /api/student", student.Create(storage))
	router.HandleFunc("GET /api/students", student.GetStudents(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetStudentById(storage))
	router.HandleFunc("PUT /api/students/{id}", student.UpdateStudentById(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteStudentById(storage))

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
