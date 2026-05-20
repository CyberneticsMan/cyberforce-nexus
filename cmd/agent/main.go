package main

import (
	"context"
	"cyberforce-nexus/internal/metrics"
	ws "cyberforce-nexus/internal/websocket"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"cyberforce-nexus/pkg/protocol"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Print("Starting agent")

	defaultAgentID, err := os.Hostname()
	if err != nil || defaultAgentID == "" {
		defaultAgentID = "agent-local"
	}

	controllerURL := flag.String("controller-url", "ws://localhost:9090/ws", "controller websocket URL")
	agentID := flag.String("agent-id", defaultAgentID, "agent identifier")
	heartbeatEvery := flag.Duration("heartbeat-interval", 30*time.Second, "heartbeat interval")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	metricsCh := make(chan protocol.Message, 16)

	go ws.StartClient(ctx, *controllerURL, *agentID, metricsCh)
	go metrics.MetricsCollector(ctx, *agentID, metricsCh)
	go func() {
		ticker := time.NewTicker(*heartbeatEvery)
		defer ticker.Stop()

		if !enqueueProtocolMessage(ctx, metricsCh, protocol.NewHeartbeatMessage(*agentID, "starting")) {
			return
		}

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if !enqueueProtocolMessage(ctx, metricsCh, protocol.NewHeartbeatMessage(*agentID, "alive")) {
					return
				}
			}
		}
	}()

	<-ctx.Done()
	log.Print("Agent shutting down")

}

func enqueueProtocolMessage(ctx context.Context, ch chan<- protocol.Message, msg protocol.Message) bool {
	select {
	case ch <- msg:
		return true
	case <-ctx.Done():
		return false
	}
}
