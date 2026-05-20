package metrics

import (
	"context"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"

	"github.com/rs/zerolog/log"
)

func MetricsCollector(ctx context.Context) {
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
			log.Info().Interface("cpu_percent", cpuPercent).Msg("CPU usage")

			// collect memory usage
			memStats, err := mem.VirtualMemory()
			if err != nil {
				log.Error().Err(err).Msg("Failed to get memory stats")
				continue
			}
			log.Info().
				Uint64("total_memory", memStats.Total).
				Uint64("used_memory", memStats.Used).
				Uint64("free_memory", memStats.Free).
				Float64("memory_percent", memStats.UsedPercent).
				Msg("Memory usage")

		case <-ctx.Done():
			log.Info().Msg("Metrics collector stopping...")
			return
		}
	}
}
