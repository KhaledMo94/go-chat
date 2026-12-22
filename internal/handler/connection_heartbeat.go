package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/KhaledMo94/go-chat/internal/logger"
	"github.com/KhaledMo94/go-chat/internal/service"
	"github.com/KhaledMo94/go-chat/internal/user"
)

// ConnectionHeartbeat records the server owning an authenticated user's TCP connection.
type ConnectionHeartbeat struct {
	heartbeats service.ConnectionHeartbeatService
}

// NewConnectionHeartbeat returns the connection-heartbeat handler.
func NewConnectionHeartbeat(heartbeats service.ConnectionHeartbeatService) *ConnectionHeartbeat {
	return &ConnectionHeartbeat{heartbeats: heartbeats}
}

// Store handles POST /connection/heartbeat for the authenticated user.
func (h *ConnectionHeartbeat) Store(c *gin.Context) {
	record, ok := user.FromContext(c.Request.Context())
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authenticated user"})
		return
	}
	if err := h.heartbeats.Store(c.Request.Context(), record.ID); err != nil {
		logger.Error("store connection heartbeat", "error", err, "user_id", record.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not store connection heartbeat"})
		return
	}
	c.Status(http.StatusNoContent)
}
