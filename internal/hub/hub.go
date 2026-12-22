package hub

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/KhaledMo94/go-chat/internal/logger"
	"github.com/KhaledMo94/go-chat/internal/model"
	"github.com/KhaledMo94/go-chat/internal/pubsub"
)

const routeTimeout = 3 * time.Second

type SenderIdentity interface {
	UserID() int64
}

type Conn interface {
	SenderIdentity
	Outbound() chan []byte
}

type BroadcastMessage interface {
	Sender() SenderIdentity
	ChatID() uint64
	Body() any
}

// MessageRouter sends a user's message to the server that owns their connection.
type MessageRouter interface {
	RouteToUser(ctx context.Context, userID int64, payload []byte) (bool, error)
}

type Hub struct {
	chatsMu    sync.RWMutex
	chats      []model.Chat
	Clients    map[Conn]bool
	Register   chan Conn
	Unregister chan Conn
	Broadcast  chan BroadcastMessage
	Deliver    chan pubsub.UserDelivery
	router     MessageRouter
}

func NewHub(chats []model.Chat, router MessageRouter) *Hub {
	return &Hub{
		chats:      append([]model.Chat(nil), chats...),
		Clients:    make(map[Conn]bool),
		Register:   make(chan Conn),
		Unregister: make(chan Conn),
		Broadcast:  make(chan BroadcastMessage),
		Deliver:    make(chan pubsub.UserDelivery),
		router:     router,
	}
}

// AddChat inserts a chat into the hub, replacing an existing chat with the same ID.
func (h *Hub) AddChat(chat model.Chat) {
	h.chatsMu.Lock()
	defer h.chatsMu.Unlock()

	for i := range h.chats {
		if chat.ID > 0 && h.chats[i].ID == chat.ID {
			h.chats[i] = chat
			return
		}
	}
	h.chats = append(h.chats, chat)
}

// RemoveChat removes the chat with id from the hub.
func (h *Hub) RemoveChat(id int64) {
	h.chatsMu.Lock()
	defer h.chatsMu.Unlock()

	for i := range h.chats {
		if h.chats[i].ID == id {
			h.chats = append(h.chats[:i], h.chats[i+1:]...)
			return
		}
	}
}

// Chats returns a snapshot of the chats currently held by the hub.
func (h *Hub) Chats() []model.Chat {
	h.chatsMu.RLock()
	defer h.chatsMu.RUnlock()

	return append([]model.Chat(nil), h.chats...)
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Clients[client] = true

		case client := <-h.Unregister:
			h.removeClient(client)

		case message := <-h.Broadcast:
			h.broadcastMessage(message)

		case delivery := <-h.Deliver:
			h.deliverToUser(delivery.UserID, delivery.Payload)
		}
	}
}
func (h *Hub) broadcastMessage(message BroadcastMessage) {
	if message == nil || message.ChatID() == 0 || message.ChatID() > uint64(1<<63-1) {
		return
	}
	sender := message.Sender()
	if sender == nil {
		return
	}

	chatID := int64(message.ChatID())
	memberIDs := make(map[int64]struct{})
	found := false
	h.chatsMu.RLock()
	for _, chat := range h.chats {
		if chat.ID != chatID {
			continue
		}
		found = true
		for _, member := range chat.Users {
			memberIDs[member.ID] = struct{}{}
		}
		break
	}
	h.chatsMu.RUnlock()
	if !found {
		return
	}
	if _, authorized := memberIDs[sender.UserID()]; !authorized {
		return
	}

	payload, err := json.Marshal(message.Body())
	if err != nil {
		return
	}

	for userID := range memberIDs {
		routed := false
		if h.router != nil {
			ctx, cancel := context.WithTimeout(context.Background(), routeTimeout)
			var err error
			routed, err = h.router.RouteToUser(ctx, userID, payload)
			cancel()
			if err != nil {
				logger.Error("route chat message", "error", err, "user_id", userID, "chat_id", chatID)
				routed = false
			}
		}
		if !routed {
			h.deliverToUser(userID, payload)
		}
	}
}

func (h *Hub) deliverToUser(userID int64, payload []byte) {
	if userID < 1 || len(payload) == 0 || !json.Valid(payload) {
		return
	}
	for client := range h.Clients {
		if client.UserID() != userID {
			continue
		}
		select {
		case client.Outbound() <- payload:
		default:
			h.removeClient(client)
		}
	}
}

func (h *Hub) removeClient(client Conn) {
	if _, exists := h.Clients[client]; !exists {
		return
	}

	delete(h.Clients, client)
	close(client.Outbound())
}
