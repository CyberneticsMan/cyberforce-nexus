package main

import (
	"net/http"

	ws "cyberforce-nexus/internal/websocket"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Print("Starting controller")

	// start websocket server on :8080
	go func() {
		if err := ws.StartServer(":8080", "/ws"); err != nil {
			log.Error().Err(err).Msg("websocket server exited")
		}
	}()

	// start controller HTTP server on :3000
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome"))
	})
	log.Print("controller http listening on :3000")
	http.ListenAndServe(":3000", r)
}
