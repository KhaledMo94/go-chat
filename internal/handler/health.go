package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/KhaledMo94/go-chat/internal/config"
)

// NamedPinger is a dependency check labeled for the health response.
type NamedPinger struct {
	Name   string
	Pinger config.Pinger
}

// Health reports the status of each pinger.
type Health struct {
	pingers []NamedPinger
}

// NewHealth returns a handler that pings every dependency.
func NewHealth(pingers []NamedPinger) *Health {
	return &Health{pingers: pingers}
}

type healthStatus struct {
	Name    string `json:"name"`
	Healthy bool   `json:"healthy"`
	Error   string `json:"error,omitempty"`
}

// Get handles GET /health.
func (h *Health) Get(c *gin.Context) {
	statuses := make([]healthStatus, 0, len(h.pingers))
	ok := true
	for _, pinger := range h.pingers {
		status := healthStatus{Name: pinger.Name}
		if pinger.Pinger == nil {
			status.Error = "pinger is nil"
			ok = false
			statuses = append(statuses, status)
			continue
		}
		result := pinger.Pinger.Ping(c.Request.Context())
		status.Healthy = result.Healthy
		if result.Err != nil {
			status.Error = result.Err.Error()
			ok = false
		}
		if !result.Healthy {
			ok = false
		}
		statuses = append(statuses, status)
	}

	code := http.StatusOK
	if !ok {
		code = http.StatusServiceUnavailable
	}
	c.JSON(code, gin.H{"statuses": statuses})
}
