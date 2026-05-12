package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/utopikcode/quickspaces-control-plane/internal/config"
	"github.com/utopikcode/quickspaces-control-plane/internal/handlers"
)

func NewServer(cfg *config.Config, db *pgxpool.Pool) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	h := handlers.NewAPIHandler(cfg, db)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", h.Health)
		r.Get("/status", h.Status)

		r.Route("/auth", func(r chi.Router) {
			r.Get("/oauth/login", h.AuthLogin)
			r.Get("/oauth/callback", h.AuthCallback)
			r.Post("/oauth/token", h.AuthToken)
			r.Post("/logout", h.AuthLogout)
		})

		r.Route("/workspaces", func(r chi.Router) {
			r.Post("/", h.CreateWorkspace)
			r.Get("/", h.ListWorkspaces)
			r.Get("/{id}", h.GetWorkspace)
			r.Put("/{id}", h.UpdateWorkspace)
			r.Delete("/{id}", h.DeleteWorkspace)
			r.Post("/{id}/start", h.StartWorkspace)
			r.Post("/{id}/stop", h.StopWorkspace)
			r.Post("/{id}/reconcile", h.ReconcileWorkspace)
		})

		r.Route("/runners", func(r chi.Router) {
			r.Post("/", h.RegisterRunner)
			r.Get("/", h.ListRunners)
			r.Get("/{id}", h.GetRunner)
			r.Post("/{id}/heartbeat", h.RecordHeartbeat)
		})

		r.Route("/events", func(r chi.Router) {
			r.Get("/", h.ListEvents)
			r.Get("/{id}", h.GetEvent)
		})
	})

	return r
}
