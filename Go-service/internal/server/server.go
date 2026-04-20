package server

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/Paulooo0/go-test/internal/config"
	"github.com/Paulooo0/go-test/internal/handler"
	"github.com/Paulooo0/go-test/internal/server/route"
)

type Server struct {
	httpSrv         *http.Server
	cfg             *config.Config
	logger          *slog.Logger
	healthHandler   *handler.HealthHandler
	studentHandler  *handler.StudentHandler
}

type Option func(*Server)

func WithLogger(l *slog.Logger) Option {
	return func(s *Server) { s.logger = l }
}

func WithConfig(c *config.Config) Option {
	return func(s *Server) { s.cfg = c }
}

func WithHealthHandler(h *handler.HealthHandler) Option {
	return func(s *Server) { s.healthHandler = h }
}

func WithStudentHandler(h *handler.StudentHandler) Option {
	return func(s *Server) { s.studentHandler = h }
}

func NewServer(opts ...Option) *Server {
	s := &Server{}
	for _, opt := range opts {
		opt(s)
	}
	s.httpSrv = &http.Server{
		Addr:    s.cfg.Server.Port,
		Handler: route.New(s.healthHandler, s.studentHandler),
	}

	return s
}

func (s *Server) Start(ctx context.Context) {
	go func() {
		log.Printf("Starting server on %s", s.cfg.Server.Port)
		if err := s.httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error("Failed to start server", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	s.logger.Info("Shutting down server...")
	if err := s.httpSrv.Shutdown(ctx); err != nil {
		s.logger.Error("Failed to gracefully shutdown server", "error", err)
		os.Exit(1)
	}

	s.logger.Info("Server stopped gracefully")
}
