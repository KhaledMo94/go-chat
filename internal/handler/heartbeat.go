package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/KhaledMo94/go-chat/internal/logger"
	"github.com/KhaledMo94/go-chat/internal/service"
	"github.com/KhaledMo94/go-chat/internal/user"
)

// Heartbeat stores and checks user presence.
type Heartbeat struct {
	heartbeats *service.HeartbeatService
}

// NewHeartbeat returns the heartbeat handlers.
func NewHeartbeat(heartbeats *service.HeartbeatService) *Heartbeat {
	return &Heartbeat{heartbeats: heartbeats}
}

// Store handles POST /heartbeat for the authenticated user.
func (h *Heartbeat) Store(c *gin.Context) {
	record, ok := user.FromContext(c.Request.Context())
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authenticated user"})
		return
	}
	if err := h.heartbeats.Store(c.Request.Context(), record.ID); err != nil {
		logger.Error("store heartbeat", "error", err, "user_id", record.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not store heartbeat"})
		return
	}
	c.Status(http.StatusNoContent)
}

// Online handles GET /users/:id/online.
func (h *Heartbeat) Online(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	online, err := h.heartbeats.Online(c.Request.Context(), id)
	if err != nil {
		logger.Error("check heartbeat", "error", err, "user_id", id)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not check heartbeat"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user_id": id, "online": online})
}
