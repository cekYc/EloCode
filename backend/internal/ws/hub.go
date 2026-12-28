// Package ws delivers live events to connected browsers and runs the shared
// editing rooms.
package ws

import (
	"encoding/json"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"

	"github.com/elocode/backend/internal/models"
)

const (
	maxOfflineMessages = 100       // kept per user until they reconnect
	maxMessageSize     = 512 << 10 // bytes accepted from a client
	sendBuffer         = 256
	pingInterval       = 30 * time.Second
	pongTimeout        = 10 * time.Second
	writeTimeout       = 10 * time.Second
)

// Identity is who a connection belongs to. It comes from a verified token, never
// from what the client claims. The zero value is an anonymous spectator.
type Identity struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
}

func (i Identity) anonymous() bool { return i.UserID == "" }

// client is one connection. A user with two open tabs has two.
type client struct {
	Identity
	send chan []byte // closed when the connection ends
	room string
}

type room struct {
	members map[*client]bool
	code    json.RawMessage // the latest code_edit, so people joining later see it
}

type Hub struct {
	mu      sync.Mutex
	clients map[*client]bool
	rooms   map[string]*room
	offline map[string][][]byte // user ID -> messages waiting for them
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*client]bool),
		rooms:   make(map[string]*room),
		offline: make(map[string][][]byte),
	}
}

// Broadcast sends an event to everyone.
func (h *Hub) Broadcast(event models.WSEvent) {
	data := encode(event)
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		c.push(data)
	}
}

// SendToUser sends an event to all of a user's connections, or keeps it until
// they are back online.
func (h *Hub) SendToUser(userID string, event models.WSEvent) {
	data := encode(event)
	h.mu.Lock()
	defer h.mu.Unlock()

	online := false
	for c := range h.clients {
		if c.UserID == userID {
			c.push(data)
			online = true
		}
	}
	if online {
		return
	}
	waiting := append(h.offline[userID], data)
	h.offline[userID] = waiting[max(0, len(waiting)-maxOfflineMessages):]
}

// OnlineCount returns how many people are connected. Tabs of the same user count once.
func (h *Hub) OnlineCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	count := 0
	users := make(map[string]bool)
	for c := range h.clients {
		if c.anonymous() || !users[c.UserID] {
			count++
		}
		users[c.UserID] = true
	}
	return count
}

// IsOnline reports whether a user has at least one open connection.
func (h *Hub) IsOnline(userID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if c.UserID == userID {
			return true
		}
	}
	return false
}

// Serve handles a connection until it closes.
func (h *Hub) Serve(conn *websocket.Conn, who Identity) {
	c := h.connect(who)
	written := make(chan struct{})
	go func() {
		defer close(written)
		writeLoop(conn, c.send)
	}()

	conn.SetReadLimit(maxMessageSize)
	alive := func(string) error { return conn.SetReadDeadline(time.Now().Add(pingInterval + pongTimeout)) }
	_ = alive("")
	conn.SetPongHandler(alive)
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			break
		}
		h.receive(c, message)
	}

	h.disconnect(c)
	<-written // conn is reused once we return, so the writer must be done with it
}

// writeLoop is the only place that writes to the connection.
func writeLoop(conn *websocket.Conn, messages <-chan []byte) {
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		kind, data := websocket.PingMessage, []byte(nil)
		select {
		case message, open := <-messages:
			if !open {
				return
			}
			kind, data = websocket.TextMessage, message
		case <-ping.C:
		}
		_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
		if err := conn.WriteMessage(kind, data); err != nil {
			return
		}
	}
}

func (h *Hub) connect(who Identity) *client {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := &client{Identity: who, send: make(chan []byte, sendBuffer)}
	h.clients[c] = true
	if !who.anonymous() {
		for _, message := range h.offline[who.UserID] {
			c.push(message)
		}
		delete(h.offline, who.UserID)
	}
	return c
}

func (h *Hub) disconnect(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.leaveRoom(c)
	delete(h.clients, c)
	close(c.send)
}

// receive handles a message from a client. Anyone may watch a room; only
// signed-in users can change what others see.
func (h *Hub) receive(c *client, message []byte) {
	var event struct {
		Type    models.WSEventType         `json:"type"`
		RoomID  string                     `json:"roomId"`
		Payload map[string]json.RawMessage `json:"payload"`
	}
	if json.Unmarshal(message, &event) != nil {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	switch event.Type {
	case models.WSEventRoomJoin:
		if event.RoomID != "" {
			h.joinRoom(c, event.RoomID)
		}
	case models.WSEventRoomLeave:
		h.leaveRoom(c)
	case models.WSEventCodeEdit, models.WSEventSandboxRun:
		r := h.rooms[c.room]
		if r == nil || c.anonymous() || event.Payload == nil {
			return
		}
		event.Payload["author"], _ = json.Marshal(c.Username)
		data := encode(models.WSEvent{Type: event.Type, RoomID: c.room, Payload: event.Payload})
		if event.Type == models.WSEventCodeEdit {
			r.code = data
		}
		for member := range r.members {
			if member != c {
				member.push(data)
			}
		}
	}
}

// --- Rooms. Callers must hold mu. ---

func (h *Hub) joinRoom(c *client, id string) {
	h.leaveRoom(c)
	r := h.rooms[id]
	if r == nil {
		r = &room{members: make(map[*client]bool)}
		h.rooms[id] = r
	}
	r.members[c] = true
	c.room = id
	if r.code != nil {
		c.push(r.code)
	}
	r.announceMembers(id)
}

func (h *Hub) leaveRoom(c *client) {
	r := h.rooms[c.room]
	if r == nil {
		return
	}
	delete(r.members, c)
	if len(r.members) == 0 {
		delete(h.rooms, c.room)
	} else {
		r.announceMembers(c.room)
	}
	c.room = ""
}

func (r *room) announceMembers(id string) {
	seen := make(map[string]bool)
	users := []Identity{}
	spectators := 0
	for member := range r.members {
		switch {
		case member.anonymous():
			spectators++
		case !seen[member.UserID]:
			seen[member.UserID] = true
			users = append(users, member.Identity)
		}
	}
	sort.Slice(users, func(i, j int) bool { return users[i].Username < users[j].Username })
	data := encode(models.WSEvent{
		Type:    models.WSEventRoomPresence,
		RoomID:  id,
		Payload: map[string]any{"users": users, "spectators": spectators},
	})
	for member := range r.members {
		member.push(data)
	}
}

// push queues a message, dropping it when the client is too slow to keep up.
// Callers must hold the hub's lock, which guarantees send is still open.
func (c *client) push(message []byte) {
	select {
	case c.send <- message:
	default:
		log.Printf("[WS] Dropped a message for %q: connection too slow", c.Username)
	}
}

func encode(event models.WSEvent) []byte {
	data, err := json.Marshal(event)
	if err != nil {
		log.Printf("[WS] Cannot encode %s event: %v", event.Type, err)
	}
	return data
}
