package main

import (
	"net/http"

	controllerui "cyberforce-nexus/internal/controller"
	ws "cyberforce-nexus/internal/websocket"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Print("Starting controller")

	// start websocket server on :9090
	go func() {
		if err := ws.StartServer(":9090", "/ws"); err != nil {
			log.Error().Err(err).Msg("websocket server exited")
		}
	}()

	// start controller HTTP server on :3000
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/", controllerui.DashboardPage)
	r.Get("/api/state", controllerui.StateHandler)
	r.Post("/api/tasks", controllerui.TaskHandler)
	r.Get("/api/metrics_history", controllerui.MetricsHistoryHandler)
	r.Get("/api/task_history", controllerui.TaskHistoryHandler)
	r.Get("/static/*", controllerui.StaticHandler)
	log.Print("controller http listening on :3000")
	http.ListenAndServe(":3000", r)
}
