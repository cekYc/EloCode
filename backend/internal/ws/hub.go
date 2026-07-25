package ws

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/elocode/backend/internal/models"
)

const (
	// Maximum offline messages buffered per user.
	maxOfflineMessages = 100
	// Interval between WebSocket pings.
	pingInterval = 30 * time.Second
	// How long to wait for a pong reply.
	pongTimeout = 10 * time.Second
)

// Hub manages all WebSocket connections and broadcasts
type Hub struct {
	mu             sync.RWMutex
	clients        map[string]*Client // userID -> Client
	offlineQueue   map[string][][]byte // userID -> buffered messages
	broadcast      chan models.WSEvent
	register       chan *Client
	unregister     chan *Client
}

// ClientMeta holds metadata about a connection.
type ClientMeta struct {
	ConnectedAt  time.Time `json:"connectedAt"`
	LastActivity time.Time `json:"lastActivity"`
}

type Client struct {
	UserID    string
	Conn      *websocket.Conn
	Send      chan []byte
	Hub       *Hub
	Languages []string // subscribed languages
	Meta      ClientMeta
}

func NewHub() *Hub {
	return &Hub{
		clients:      make(map[string]*Client),
		offlineQueue: make(map[string][][]byte),
		broadcast:    make(chan models.WSEvent, 256),
		register:     make(chan *Client),
		unregister:   make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.UserID] = client
			// Deliver any queued offline messages
			if msgs, ok := h.offlineQueue[client.UserID]; ok && len(msgs) > 0 {
				log.Printf("[WS] Delivering %d offline messages to %s", len(msgs), client.UserID)
				for _, msg := range msgs {
					select {
					case client.Send <- msg:
					default:
						// Buffer full, discard oldest
					}
				}
				delete(h.offlineQueue, client.UserID)
			}
			h.mu.Unlock()
			log.Printf("[WS] Client connected: %s (online=%d)", client.UserID, h.getOnlineCountLocked())

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.UserID]; ok {
				delete(h.clients, client.UserID)
				close(client.Send)
			}
			h.mu.Unlock()
			log.Printf("[WS] Client disconnected: %s", client.UserID)

		case event := <-h.broadcast:
			data, err := json.Marshal(event)
			if err != nil {
				log.Printf("[WS] Marshal error: %v", err)
				continue
			}
			h.mu.RLock()
			for _, client := range h.clients {
				select {
				case client.Send <- data:
					client.Meta.LastActivity = time.Now()
				default:
					// Client buffer full, skip
				}
			}
			h.mu.RUnlock()
		}
	}
}

// BroadcastEvent sends an event to all connected clients
func (h *Hub) BroadcastEvent(event models.WSEvent) {
	h.broadcast <- event
}

// SendToUser sends an event to a specific user. If the user is offline, the
// message is buffered (up to maxOfflineMessages) and delivered on reconnect.
func (h *Hub) SendToUser(userID string, event models.WSEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	client, ok := h.clients[userID]
	if ok {
		select {
		case client.Send <- data:
			client.Meta.LastActivity = time.Now()
		default:
		}
		return
	}

	// User is offline — buffer the message
	queue := h.offlineQueue[userID]
	if len(queue) >= maxOfflineMessages {
		// Drop oldest to make room
		queue = queue[1:]
	}
	h.offlineQueue[userID] = append(queue, data)
	log.Printf("[WS] Queued offline message for %s (buffered=%d)", userID, len(h.offlineQueue[userID]))
}

// Register adds a client to the hub
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister removes a client from the hub
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// HandleConnection manages the lifecycle of a WebSocket connection
func (h *Hub) HandleConnection(c *websocket.Conn, userID string) {
	now := time.Now()
	client := &Client{
		UserID: userID,
		Conn:   c,
		Send:   make(chan []byte, 256),
		Hub:    h,
		Meta: ClientMeta{
			ConnectedAt:  now,
			LastActivity: now,
		},
	}

	h.Register(client)
	defer h.Unregister(client)

	// Writer goroutine — sends queued messages and periodic pings
	done := make(chan struct{})
	go func() {
		defer close(done)
		pingTicker := time.NewTicker(pingInterval)
		defer pingTicker.Stop()

		for {
			select {
			case msg, ok := <-client.Send:
				if !ok {
					return
				}
				if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
					return
				}
			case <-pingTicker.C:
				// Send a WebSocket ping frame
				if err := c.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}()

	// Set pong handler — update last activity on pong
	c.SetPongHandler(func(appData string) error {
		h.mu.Lock()
		if cl, ok := h.clients[userID]; ok {
			cl.Meta.LastActivity = time.Now()
		}
		h.mu.Unlock()
		return nil
	})

	// Reader goroutine (keep connection alive, handle incoming messages)
	for {
		_, _, err := c.ReadMessage()
		if err != nil {
			break
		}
		h.mu.Lock()
		if cl, ok := h.clients[userID]; ok {
			cl.Meta.LastActivity = time.Now()
		}
		h.mu.Unlock()
	}

	// Wait for writer to finish
	<-done
}

// GetOnlineCount returns the number of connected clients
func (h *Hub) GetOnlineCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// getOnlineCountLocked returns the count while mu is already held.
func (h *Hub) getOnlineCountLocked() int {
	return len(h.clients)
}

// GetOnlineUsers returns the list of connected user IDs
func (h *Hub) GetOnlineUsers() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	users := make([]string, 0, len(h.clients))
	for id := range h.clients {
		users = append(users, id)
	}
	return users
}

// IsOnline checks if a specific user is currently connected
func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[userID]
	return ok
}

// GetOfflineQueueSize returns the number of buffered messages for a user
func (h *Hub) GetOfflineQueueSize(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.offlineQueue[userID])
}
