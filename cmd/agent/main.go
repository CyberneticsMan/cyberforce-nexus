package main

import (
	"context"
	"cyberforce-nexus/internal/metrics"
	ws "cyberforce-nexus/internal/websocket"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Print("Starting agent")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go metrics.MetricsCollector(ctx)

	ws.StartClient()

	<-ctx.Done()
	log.Print("Agent shutting down")

}
