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

// Hub manages all WebSocket connections, offline queues, and collaborative review rooms.
type Hub struct {
	mu           sync.RWMutex
	clients      map[string]*Client            // userID -> Client
	offlineQueue map[string][][]byte           // userID -> buffered messages
	rooms        map[string]map[string]*Client // roomID -> (userID -> Client)
	broadcast    chan models.WSEvent
	register     chan *Client
	unregister   chan *Client
}

// ClientMeta holds metadata about a connection.
type ClientMeta struct {
	ConnectedAt  time.Time `json:"connectedAt"`
	LastActivity time.Time `json:"lastActivity"`
}

type Client struct {
	UserID    string
	RoomID    string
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
		rooms:        make(map[string]map[string]*Client),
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
				if client.RoomID != "" {
					if room, exists := h.rooms[client.RoomID]; exists {
						delete(room, client.UserID)
						if len(room) == 0 {
							delete(h.rooms, client.RoomID)
						}
					}
				}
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

// JoinRoom adds a client to a collaborative review arena room
func (h *Hub) JoinRoom(roomID, userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.rooms[roomID]; !ok {
		h.rooms[roomID] = make(map[string]*Client)
	}
	if cl, ok := h.clients[userID]; ok {
		cl.RoomID = roomID
		h.rooms[roomID][userID] = cl
	}
	log.Printf("[WS-Arena] User %s joined room %s (occupants=%d)", userID, roomID, len(h.rooms[roomID]))
}

// LeaveRoom removes a client from a review room
func (h *Hub) LeaveRoom(roomID, userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if room, ok := h.rooms[roomID]; ok {
		delete(room, userID)
		if len(room) == 0 {
			delete(h.rooms, roomID)
		}
	}
	if cl, ok := h.clients[userID]; ok {
		if cl.RoomID == roomID {
			cl.RoomID = ""
		}
	}
	log.Printf("[WS-Arena] User %s left room %s", userID, roomID)
}

// BroadcastToRoom sends a WebSocket event to all peers in a room except the sender
func (h *Hub) BroadcastToRoom(roomID, senderUserID string, event models.WSEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	room, ok := h.rooms[roomID]
	if !ok {
		return
	}
	for id, cl := range room {
		if id == senderUserID {
			continue
		}
		select {
		case cl.Send <- data:
			cl.Meta.LastActivity = time.Now()
		default:
		}
	}
}

// BroadcastEvent sends an event to all connected clients
func (h *Hub) BroadcastEvent(event models.WSEvent) {
	h.broadcast <- event
}

// SendToUser sends an event to a specific user. If offline, the message is buffered.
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

	queue := h.offlineQueue[userID]
	if len(queue) >= maxOfflineMessages {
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

// HandleConnection manages the lifecycle of a WebSocket connection & live collaborative rooms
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
				if err := c.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}()

	c.SetPongHandler(func(appData string) error {
		h.mu.Lock()
		if cl, ok := h.clients[userID]; ok {
			cl.Meta.LastActivity = time.Now()
		}
		h.mu.Unlock()
		return nil
	})

	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			break
		}
		h.mu.Lock()
		if cl, ok := h.clients[userID]; ok {
			cl.Meta.LastActivity = time.Now()
		}
		h.mu.Unlock()

		// Parse room collaboration signals
		var event models.WSEvent
		if err := json.Unmarshal(msg, &event); err == nil && event.RoomID != "" {
			switch event.Type {
			case models.WSEventRoomJoin:
				h.JoinRoom(event.RoomID, userID)
			case models.WSEventRoomLeave:
				h.LeaveRoom(event.RoomID, userID)
			case models.WSEventCodeEdit, models.WSEventCursorMove, models.WSEventCommentAdd, models.WSEventSandboxRun:
				h.BroadcastToRoom(event.RoomID, userID, event)
			}
		}
	}

	<-done
}

func (h *Hub) GetOnlineCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

func (h *Hub) getOnlineCountLocked() int {
	return len(h.clients)
}

func (h *Hub) GetOnlineUsers() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	users := make([]string, 0, len(h.clients))
	for id := range h.clients {
		users = append(users, id)
	}
	return users
}

func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[userID]
	return ok
}

func (h *Hub) GetOfflineQueueSize(userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.offlineQueue[userID])
}
