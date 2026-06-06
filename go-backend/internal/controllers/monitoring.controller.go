package controllers

import (
	"errors"
	"fmt"
	"math/rand"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
)

var StartTime = time.Now()

type MonitoringController struct {
	b BaseController
}

func NewMonitoringController() *MonitoringController {
	return &MonitoringController{}
}

type Resp struct {
	status string
}

func formatDuration(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, seconds)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

func bToMb(b uint64) float64 {
	return float64(b) / 1024 / 1024
}

func (m *MonitoringController) GetHeath(ctx *gin.Context) {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	resp := gin.H{
		"status":           "ok",
		"timestamp":        time.Now(),
		"uptime":           time.Since(StartTime),
		"uptime_formatted": formatDuration(time.Since(StartTime)),
		"memory": gin.H{
			"rss":          bToMb(memStats.Sys),
			"heapTotal":    bToMb(memStats.HeapSys),
			"heapUsed":     bToMb(memStats.HeapAlloc),
			"external":     bToMb(memStats.HeapReleased),
			"arrayBuffers": bToMb(memStats.StackInuse),
			"totalAlloc":   bToMb(memStats.TotalAlloc),
			"mallocs":      memStats.Mallocs,
			"frees":        memStats.Frees,
			"gcCycles":     memStats.NumGC,
		},
	}
	m.b.HandleRequest(ctx, func() (any, error) {
		return resp, nil
	})
}

func (m *MonitoringController) GetReadiness(ctx *gin.Context) {
	m.b.HandleRequest(ctx, func() (any, error) {
		return gin.H{
			"status": "oke",
		}, nil
	})
}

func (m *MonitoringController) GetLiveness(ctx *gin.Context) {
	m.b.HandleRequest(ctx, func() (any, error) {
		return gin.H{
			"status": "oke",
		}, nil
	})
}

func (m *MonitoringController) SimulateError(ctx *gin.Context) {
	m.b.HandleRequest(ctx, func() (any, error) {
		n := rand.Intn(3)
		if n == 1 {
			return errors.New("Simulated 501 Internal Server Error"), nil
		}
		if n == 2 {
			return errors.New("Simulated 502 Internal Server Error"), nil
		}
		return errors.New("Simulated 500 Internal Server Error"), nil
	})
}
