package ws

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/elocode/backend/internal/models"
)

var (
	ada = Identity{UserID: "1", Username: "ada"}
	bob = Identity{UserID: "2", Username: "bob"}
)

// received drains what has been queued for a client.
func received(c *client) string {
	var all []string
	for {
		select {
		case m, open := <-c.send:
			if !open {
				return strings.Join(all, "\n")
			}
			all = append(all, string(m))
		default:
			return strings.Join(all, "\n")
		}
	}
}

func send(h *Hub, c *client, event string) { h.receive(c, []byte(event)) }

func TestTwoTabsOfOneUser(t *testing.T) {
	h := NewHub()
	first, second := h.connect(ada), h.connect(ada)
	if h.OnlineCount() != 1 {
		t.Fatalf("one person with two tabs counted as %d", h.OnlineCount())
	}

	h.disconnect(first)
	h.SendToUser(ada.UserID, models.WSEvent{Type: "elo_update"})
	if !strings.Contains(received(second), "elo_update") {
		t.Fatal("closing one tab must not cut off the other")
	}
	if !h.IsOnline(ada.UserID) || h.IsOnline(bob.UserID) {
		t.Fatal("only ada is online")
	}
}

func TestSpectatorsDoNotReplaceEachOther(t *testing.T) {
	h := NewHub()
	a, b := h.connect(Identity{}), h.connect(Identity{})
	h.Broadcast(models.WSEvent{Type: "new_question"})
	if h.OnlineCount() != 2 || received(a) == "" || received(b) == "" {
		t.Fatal("every spectator must receive broadcasts")
	}
}

func TestMessagesWaitForOfflineUsers(t *testing.T) {
	h := NewHub()
	for range maxOfflineMessages + 20 {
		h.SendToUser(ada.UserID, models.WSEvent{Type: "notification"})
	}
	if got := len(strings.Split(received(h.connect(ada)), "\n")); got != maxOfflineMessages {
		t.Fatalf("delivered %d messages, want %d", got, maxOfflineMessages)
	}
	if received(h.connect(ada)) != "" {
		t.Fatal("messages must be delivered once")
	}
}

func TestRoomSharesEditsAndPresence(t *testing.T) {
	h := NewHub()
	a, b := h.connect(ada), h.connect(bob)
	send(h, a, `{"type":"room_join","roomId":"q1"}`)
	send(h, a, `{"type":"code_edit","roomId":"q1","payload":{"code":"v2","author":"someone else"}}`)
	received(a)

	send(h, b, `{"type":"room_join","roomId":"q1"}`)
	joined := received(b)
	if !strings.Contains(joined, `"code":"v2"`) || !strings.Contains(joined, `"author":"ada"`) || strings.Contains(joined, "someone else") {
		t.Fatalf("a newcomer must get the current code with its real author: %s", joined)
	}

	var presence struct {
		Payload struct{ Users []Identity }
	}
	if err := json.Unmarshal([]byte(received(a)), &presence); err != nil || len(presence.Payload.Users) != 2 {
		t.Fatalf("unexpected presence: %+v, %v", presence, err)
	}

	h.disconnect(b)
	if left := received(a); !strings.Contains(left, "room_presence") || strings.Contains(left, "bob") {
		t.Fatalf("leaving must be announced: %s", left)
	}
}

func TestSpectatorsCannotEdit(t *testing.T) {
	h := NewHub()
	a, guest := h.connect(ada), h.connect(Identity{})
	send(h, a, `{"type":"room_join","roomId":"q1"}`)
	send(h, guest, `{"type":"room_join","roomId":"q1"}`)
	received(a)
	send(h, guest, `{"type":"code_edit","roomId":"q1","payload":{"code":"vandalism"}}`)
	send(h, guest, `not json`)
	if got := received(a); got != "" {
		t.Fatalf("spectator edit went through: %s", got)
	}
}
