package client

import (
	"context"
	"encoding/json/v2"
	"time"

	"github.com/gorilla/websocket"

	"github.com/KhaledMo94/go-chat/internal/hub"
	"github.com/KhaledMo94/go-chat/internal/logger"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512 * 1024
	sendBuffer     = 256
	authorizeWait  = 3 * time.Second
)

type Client struct {
	ID          int64
	Conn        *websocket.Conn
	Send        chan []byte
	Hub         *hub.Hub
	ChatMembers repository.ChatMemberAuthorizer
}

type Message struct {
	ChatID  uint64 `json:"chat_id"`
	Content string `json:"content"`
}

type BroadcastMessage struct {
	Client  *Client
	Message Message
}

// New returns a client registered against hub. Send is buffered so a slow reader is not dropped immediately.
func New(userID int64, conn *websocket.Conn, h *hub.Hub, chatMembers repository.ChatMemberAuthorizer) *Client {
	return &Client{
		ID:          userID,
		Conn:        conn,
		Send:        make(chan []byte, sendBuffer),
		Hub:         h,
		ChatMembers: chatMembers,
	}
}

func (c *Client) UserID() int64 { return c.ID }

func (m *BroadcastMessage) Sender() hub.SenderIdentity {
	if m == nil || m.Client == nil {
		return nil
	}
	return m.Client
}

func (m *BroadcastMessage) ChatID() uint64 { return m.Message.ChatID }

func (m *BroadcastMessage) Body() any { return m.Message }

func (c *Client) Outbound() chan []byte {
	return c.Send
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error("websocket read", "error", err, "client_id", c.ID)
			}
			break
		}
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			logger.Error("websocket read", "error", err, "client_id", c.ID)
			continue
		}
		if msg.ChatID == 0 || msg.ChatID > uint64(1<<63-1) {
			c.writeClose(websocket.ClosePolicyViolation, "invalid chat_id")
			break
		}

		ctx, cancel := context.WithTimeout(context.Background(), authorizeWait)
		authorized, err := c.ChatMembers.IsMember(ctx, int64(msg.ChatID), c.ID)
		cancel()
		if err != nil {
			logger.Error("websocket chat authorization lookup", "error", err, "chat_id", msg.ChatID, "client_id", c.ID)
			c.writeClose(websocket.CloseInternalServerErr, "chat authorization unavailable")
			break
		}
		if !authorized {
			logger.Error("websocket user is not a chat member", "chat_id", msg.ChatID, "client_id", c.ID)
			c.writeClose(websocket.ClosePolicyViolation, "not authorized for chat")
			break
		}

		c.Hub.Broadcast <- &BroadcastMessage{
			Client:  c,
			Message: msg,
		}
	}

}

func (c *Client) writeClose(code int, message string) {
	if err := c.Conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, message), time.Now().Add(writeWait)); err != nil {
		logger.Error("websocket close", "error", err, "client_id", c.ID)
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))

			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				logger.Error("websocket write", "error", err, "client_id", c.ID)
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))

			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
