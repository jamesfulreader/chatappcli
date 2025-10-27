package hub

import "fmt"

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			fmt.Printf("Client registered: %s (total: %d)\n", client.conn.RemoteAddr(), len(h.clients))
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				fmt.Printf("Client registered: %s (total: %d)\n", client.conn.RemoteAddr(), len(h.clients))
			}

		case message := <-h.broadcast:
			fmt.Printf("Broadcasting message to %d clients: %s\n", len(h.clients), string(message))
			for client := range h.clients {
				select {
				case client.send <- message:
					// msg sent successfully
				default:
					// clients send channel is full remove client
					close(client.send)
					delete(h.clients, client)
					fmt.Printf("client sent buffer full, removed: %s\n", client.conn.RemoteAddr())
				}
			}
		}
	}
}

func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

func (h *Hub) UnregisterClient(client *Client) {
	h.unregister <- client
}
