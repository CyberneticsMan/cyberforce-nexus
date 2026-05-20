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

	"cyberforce-nexus/pkg/protocol"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Print("Starting agent")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	metricsCh := make(chan protocol.Message, 16)
	agentID, err := os.Hostname()
	if err != nil || agentID == "" {
		agentID = "agent-local"
	}

	go ws.StartClient(ctx, agentID, metricsCh)
	go metrics.MetricsCollector(ctx, agentID, metricsCh)

	<-ctx.Done()
	log.Print("Agent shutting down")

}
