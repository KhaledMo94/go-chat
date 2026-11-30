package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/KhaledMo94/go-chat/internal/client"
	"github.com/KhaledMo94/go-chat/internal/hub"
	"github.com/KhaledMo94/go-chat/internal/logger"
	"github.com/KhaledMo94/go-chat/internal/user"
)

// Socket upgrades authenticated requests and joins them to the hub.
type Socket struct {
	hub *hub.Hub
}

// NewSocket returns the websocket handler.
func NewSocket(h *hub.Hub) *Socket {
	return &Socket{hub: h}
}

// Connect handles GET /connect.
func (s *Socket) Connect(c *gin.Context) {
	record, ok := user.FromContext(c.Request.Context())
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authenticated user"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Error("websocket upgrade", "error", err)
		return
	}

	cl := client.New(strconv.FormatInt(record.ID, 10), conn, s.hub)
	s.hub.Register <- cl
	go cl.WritePump()
	go cl.ReadPump()
}
