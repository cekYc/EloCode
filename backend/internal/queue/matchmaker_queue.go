package queue

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// QueueItem represents a question waiting for expert assignment.
type QueueItem struct {
	QuestionID string    `json:"questionId"`
	AuthorID   string    `json:"authorId"`
	Language   string    `json:"language"`
	Difficulty string    `json:"difficulty"`
	MinElo     int       `json:"minElo"`
	Bounty     int       `json:"bounty"`
	EnqueuedAt time.Time `json:"enqueuedAt"`
	MatchedTo  string    `json:"matchedTo"` // expert user ID once matched
	Status     string    `json:"status"`    // pending, matched, expired, cancelled
}

// QueueStats holds aggregate statistics about the matchmaking queue.
type QueueStats struct {
	TotalPending   int            `json:"totalPending"`
	TotalMatched   int            `json:"totalMatched"`
	AvgWaitSeconds float64        `json:"avgWaitSeconds"`
	DepthByLang    map[string]int `json:"depthByLanguage"`
}

// MatchmakerQueue is a priority-based, thread-safe matchmaking queue.
type MatchmakerQueue struct {
	items []*QueueItem
	mu    sync.RWMutex
}

// NewMatchmakerQueue creates a new empty queue.
func NewMatchmakerQueue() *MatchmakerQueue {
	return &MatchmakerQueue{
		items: make([]*QueueItem, 0),
	}
}

// Enqueue adds an item to the queue, then re-sorts by priority.
func (q *MatchmakerQueue) Enqueue(item *QueueItem) {
	q.mu.Lock()
	defer q.mu.Unlock()

	item.Status = "pending"
	item.EnqueuedAt = time.Now()
	q.items = append(q.items, item)
	q.sortLocked()
}

// Dequeue removes and returns the highest-priority pending item, or nil.
func (q *MatchmakerQueue) Dequeue() *QueueItem {
	q.mu.Lock()
	defer q.mu.Unlock()

	for i, item := range q.items {
		if item.Status == "pending" {
			q.items = append(q.items[:i], q.items[i+1:]...)
			return item
		}
	}
	return nil
}

// RemoveByID removes an item by its QuestionID. Returns an error if not found.
func (q *MatchmakerQueue) RemoveByID(questionID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	for i, item := range q.items {
		if item.QuestionID == questionID {
			q.items = append(q.items[:i], q.items[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("queue item %s not found", questionID)
}

// GetAllItems returns a snapshot of every item in the queue, regardless of status.
// Items keep their priority order (bounty desc, then oldest first).
func (q *MatchmakerQueue) GetAllItems() []*QueueItem {
	q.mu.RLock()
	defer q.mu.RUnlock()

	out := make([]*QueueItem, len(q.items))
	copy(out, q.items)
	return out
}

// GetPendingItems returns a snapshot of all items with status "pending".
func (q *MatchmakerQueue) GetPendingItems() []*QueueItem {
	q.mu.RLock()
	defer q.mu.RUnlock()

	pending := make([]*QueueItem, 0)
	for _, item := range q.items {
		if item.Status == "pending" {
			pending = append(pending, item)
		}
	}
	return pending
}

// MarkMatched sets the item status to matched and records the expert.
func (q *MatchmakerQueue) MarkMatched(questionID, expertID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	for _, item := range q.items {
		if item.QuestionID == questionID {
			item.Status = "matched"
			item.MatchedTo = expertID
			return nil
		}
	}
	return fmt.Errorf("queue item %s not found", questionID)
}

// GetQueueStatus computes aggregate statistics.
func (q *MatchmakerQueue) GetQueueStatus() QueueStats {
	q.mu.RLock()
	defer q.mu.RUnlock()

	stats := QueueStats{
		DepthByLang: make(map[string]int),
	}

	now := time.Now()
	var totalWait float64
	pendingCount := 0

	for _, item := range q.items {
		switch item.Status {
		case "pending":
			stats.TotalPending++
			stats.DepthByLang[item.Language]++
			totalWait += now.Sub(item.EnqueuedAt).Seconds()
			pendingCount++
		case "matched":
			stats.TotalMatched++
		}
	}

	if pendingCount > 0 {
		stats.AvgWaitSeconds = totalWait / float64(pendingCount)
	}

	return stats
}

// sortLocked sorts items by bounty descending, then by enqueue time ascending.
// Must be called with mu held.
func (q *MatchmakerQueue) sortLocked() {
	sort.SliceStable(q.items, func(i, j int) bool {
		if q.items[i].Bounty != q.items[j].Bounty {
			return q.items[i].Bounty > q.items[j].Bounty
		}
		return q.items[i].EnqueuedAt.Before(q.items[j].EnqueuedAt)
	})
}
