package handler

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/gotd/td/tg"
)

func formatUptime(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func (h *Handler) handlePingCommand(ctx context.Context, e tg.Entities, msg *tg.Message, userID int64) error {
	start := time.Now()
	_, err := h.client.API().UpdatesGetState(ctx)
	var latencyStr string
	if err == nil {
		latencyStr = fmt.Sprintf(" (%d ms)", time.Since(start).Milliseconds())
	} else {
		latencyStr = " (Gagal mengukur latency)"
	}

	// Uptime
	uptimeStr := formatUptime(time.Since(h.startTime))

	// Goroutines
	numGoroutines := runtime.NumGoroutine()

	// Memory usage
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	memAllocMB := float64(mem.Alloc) / 1024 / 1024

	pingResponse := fmt.Sprintf("Pong! 🏓%s\n\n"+
		"<b>System Performance:</b>\n"+
		" • Uptime : %s\n"+
		" • Memory : %.2f MB\n"+
		" • Goroutines : %d",
		latencyStr,
		uptimeStr,
		memAllocMB,
		numGoroutines,
	)

	h.sendToUser(ctx, e, userID, pingResponse)
	return nil
}
