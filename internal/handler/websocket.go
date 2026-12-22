package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/KhaledMo94/go-chat/internal/client"
	"github.com/KhaledMo94/go-chat/internal/hub"
	"github.com/KhaledMo94/go-chat/internal/logger"
	"github.com/KhaledMo94/go-chat/internal/repository"
	"github.com/KhaledMo94/go-chat/internal/user"
)

// Socket upgrades authenticated requests and joins them to the hub.
type Socket struct {
	hub         *hub.Hub
	chatMembers repository.ChatMemberAuthorizer
}

// NewSocket returns the websocket handler.
func NewSocket(h *hub.Hub, chatMembers repository.ChatMemberAuthorizer) *Socket {
	return &Socket{hub: h, chatMembers: chatMembers}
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

	cl := client.New(record.ID, conn, s.hub, s.chatMembers)
	s.hub.Register <- cl
	go cl.WritePump()
	go cl.ReadPump()
}
