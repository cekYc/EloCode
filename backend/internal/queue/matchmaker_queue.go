package queue

import (
	"slices"
	"sync"
	"time"
)

const (
	StatusPending = "pending"
	StatusMatched = "matched"
)

// QueueItem is a question in matchmaking. It stays here until it is solved.
type QueueItem struct {
	QuestionID string    `json:"questionId"`
	AuthorID   string    `json:"authorId"`
	Title      string    `json:"title"`
	Language   string    `json:"language"`
	Difficulty string    `json:"difficulty"`
	MinElo     int       `json:"minElo"`
	Bounty     int       `json:"bounty"`
	EnqueuedAt time.Time `json:"enqueuedAt"`
	MatchedTo  string    `json:"matchedTo"` // expert user ID once matched
	Status     string    `json:"status"`
}

type QueueStats struct {
	TotalPending   int
	TotalMatched   int
	AvgWaitSeconds float64 // of the questions still waiting
}

// MatchmakerQueue is a thread-safe queue ordered by bounty, then by waiting time.
type MatchmakerQueue struct {
	mu    sync.RWMutex
	items []QueueItem
}

func NewMatchmakerQueue() *MatchmakerQueue {
	return &MatchmakerQueue{}
}

func (q *MatchmakerQueue) Enqueue(item QueueItem) {
	q.mu.Lock()
	defer q.mu.Unlock()
	item.Status = StatusPending
	if item.EnqueuedAt.IsZero() {
		item.EnqueuedAt = time.Now()
	}
	q.items = append(q.items, item)
	slices.SortStableFunc(q.items, func(a, b QueueItem) int {
		if a.Bounty != b.Bounty {
			return b.Bounty - a.Bounty
		}
		return a.EnqueuedAt.Compare(b.EnqueuedAt)
	})
}

// Remove takes a question out of the queue and returns it.
func (q *MatchmakerQueue) Remove(questionID string) (QueueItem, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	i := q.index(questionID)
	if i < 0 {
		return QueueItem{}, false
	}
	item := q.items[i]
	q.items = slices.Delete(q.items, i, i+1)
	return item, true
}

// MarkMatched assigns a waiting question to an expert. It reports false when the
// question is gone or was matched already.
func (q *MatchmakerQueue) MarkMatched(questionID, expertID string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	i := q.index(questionID)
	if i < 0 || q.items[i].Status != StatusPending {
		return false
	}
	q.items[i].Status = StatusMatched
	q.items[i].MatchedTo = expertID
	return true
}

// ReleaseExpert puts the questions of an expert who left back in line.
func (q *MatchmakerQueue) ReleaseExpert(expertID string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.items {
		if q.items[i].MatchedTo == expertID {
			q.items[i].Status = StatusPending
			q.items[i].MatchedTo = ""
		}
	}
}

// Items returns a snapshot in priority order.
func (q *MatchmakerQueue) Items() []QueueItem {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return append([]QueueItem{}, q.items...)
}

func (q *MatchmakerQueue) Stats() QueueStats {
	var stats QueueStats
	var waited time.Duration
	for _, item := range q.Items() {
		if item.Status == StatusPending {
			stats.TotalPending++
			waited += time.Since(item.EnqueuedAt)
		} else {
			stats.TotalMatched++
		}
	}
	if stats.TotalPending > 0 {
		stats.AvgWaitSeconds = waited.Seconds() / float64(stats.TotalPending)
	}
	return stats
}

// index must be called with mu held.
func (q *MatchmakerQueue) index(questionID string) int {
	return slices.IndexFunc(q.items, func(item QueueItem) bool { return item.QuestionID == questionID })
}
