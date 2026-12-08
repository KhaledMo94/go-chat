package hub

type Conn interface {
	Outbound() chan []byte
}

type Hub struct {
	Clients    map[Conn]bool
	Register   chan Conn
	Unregister chan Conn
	Broadcast  chan []byte
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[Conn]bool),
		Register:   make(chan Conn),
		Unregister: make(chan Conn),
		Broadcast:  make(chan []byte),
	}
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
		}
	}
}

func (h *Hub) broadcastMessage(message []byte) {
	for client := range h.Clients {
		select {
		case client.Outbound() <- message:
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
