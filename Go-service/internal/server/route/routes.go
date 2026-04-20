package route

import (
	"net/http"

	"github.com/Paulooo0/go-test/internal/handler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func New(
	healthHandler *handler.HealthHandler,
	studentHandler *handler.StudentHandler,
) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.AllowContentType("application/json", "application/pdf"))

	r.Get("/health", healthHandler.HealthRoute)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/students", func(r chi.Router) {
			r.Get("/{id}/report", studentHandler.GetStudentReport)
		})
	})

	return r
}
