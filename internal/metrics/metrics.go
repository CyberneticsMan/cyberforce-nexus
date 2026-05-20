package metrics

import (
	"context"
	"time"

	"cyberforce-nexus/pkg/protocol"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"

	"github.com/rs/zerolog/log"
)

func MetricsCollector(ctx context.Context, agentID string, out chan<- protocol.Message) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	// collect metrics every 10 seconds until context is cancelled
	for {
		select {
		case <-ticker.C:
			log.Info().Msg("Collecting metrics...")
			// collect CPU usage
			cpuPercent, err := cpu.Percent(0, false)
			if err != nil {
				log.Error().Err(err).Msg("Failed to get CPU percent")
				continue
			}
			cpuUsage := 0.0
			if len(cpuPercent) > 0 {
				cpuUsage = cpuPercent[0]
			}

			// collect memory usage
			memStats, err := mem.VirtualMemory()
			if err != nil {
				log.Error().Err(err).Msg("Failed to get memory stats")
				continue
			}
			memUsage := memStats.UsedPercent
			log.Info().
				Float64("cpu_percent", cpuUsage).
				Uint64("total_memory", memStats.Total).
				Uint64("used_memory", memStats.Used).
				Uint64("free_memory", memStats.Free).
				Float64("memory_percent", memUsage).
				Msg("Memory usage")

			msg := protocol.NewMetricsMessage(agentID, cpuUsage, memUsage)
			select {
			case out <- msg:
				log.Info().Str("agent_id", agentID).Msg("Queued metrics for controller")
			default:
				log.Warn().Str("agent_id", agentID).Msg("Metrics queue full, dropping sample")
			}

		case <-ctx.Done():
			log.Info().Msg("Metrics collector stopping...")
			return
		}
	}
}
