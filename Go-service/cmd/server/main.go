package main

import (
	"context"
	"log/slog"

	"github.com/Paulooo0/go-test/internal/config"
	"github.com/Paulooo0/go-test/internal/handler"
	"github.com/Paulooo0/go-test/internal/server"
	"github.com/Paulooo0/go-test/internal/service/authservice"
	"github.com/Paulooo0/go-test/internal/service/reportservice"
)

func main() {
	logger := slog.Default()
	cfg := config.Load(logger)

	healthHandler := handler.NewHealthHandler()
	reportService := reportservice.NewReportService(logger)
	authService := authservice.NewAuthService(cfg.Backend.APIURL, logger)
	studentHandler := handler.NewStudentHandler(
		logger,
		cfg.Backend.APIURL,
		cfg.Backend.Username,
		cfg.Backend.Password,
		authService,
		reportService,
	)

	srv := server.NewServer(
		server.WithLogger(logger),
		server.WithConfig(cfg),
		server.WithHealthHandler(healthHandler),
		server.WithStudentHandler(studentHandler),
	)

	srv.Start(context.Background())
}
