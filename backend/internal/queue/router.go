// Package queue matches open questions with online experts.
package queue

import (
	"log"
	"sync"
	"time"

	"github.com/elocode/backend/internal/models"
)

const (
	matchInterval = 5 * time.Second
	maxHistory    = 1000
	// Long enough to reload the page or lose the connection for a moment.
	offlineGrace = time.Minute
)

// Broadcaster is the part of the WebSocket hub the router needs.
type Broadcaster interface {
	Broadcast(event models.WSEvent)
	SendToUser(userID string, event models.WSEvent)
	IsOnline(userID string) bool
}

// MatchResult records an expert being assigned to a question.
type MatchResult struct {
	QuestionID      string    `json:"questionId"`
	QuestionTitle   string    `json:"questionTitle"`
	AuthorID        string    `json:"authorId"`
	ExpertID        string    `json:"expertId"`
	ExpertUsername  string    `json:"expertUsername"`
	Language        string    `json:"language"`
	Difficulty      string    `json:"difficulty"`
	Bounty          int       `json:"bounty"`
	MatchScore      float64   `json:"matchScore"`
	EstResponseSecs int       `json:"estimatedResponseSeconds"`
	MatchedAt       time.Time `json:"matchedAt"`
}

// Router assigns waiting questions to experts. The queue lives in memory;
// questions are also published to Redis Streams when that is configured.
type Router struct {
	queue       *MatchmakerQueue
	pool        *ExpertPool
	redis       *RedisStreamClient // nil when Redis is not configured
	broadcaster Broadcaster
	onMatch     func(MatchResult)
	grace       time.Duration // how long an expert may be disconnected

	mu      sync.RWMutex
	history []MatchResult // oldest first

	stop chan struct{}
}

// NewRouter creates a router. onMatch is called for every match, before anyone is
// notified, so the match can be saved.
func NewRouter(broadcaster Broadcaster, redis *RedisStreamClient, onMatch func(MatchResult)) *Router {
	return &Router{
		queue:       NewMatchmakerQueue(),
		pool:        NewExpertPool(),
		redis:       redis,
		broadcaster: broadcaster,
		onMatch:     onMatch,
		grace:       offlineGrace,
		stop:        make(chan struct{}),
	}
}

func itemFor(q *models.Question) QueueItem {
	return QueueItem{
		QuestionID: q.ID,
		AuthorID:   q.AuthorID,
		Title:      q.Title,
		Language:   q.Language,
		Difficulty: string(q.Difficulty),
		MinElo:     q.MinElo,
		Bounty:     q.Bounty,
		EnqueuedAt: q.CreatedAt,
	}
}

// Enqueue starts looking for an expert for a new question.
func (r *Router) Enqueue(q *models.Question) {
	item := itemFor(q)
	r.queue.Enqueue(item)
	if r.redis != nil {
		if err := r.redis.PublishQuestion(&item); err != nil {
			log.Printf("[Router] Redis publish failed (matching in memory only): %v", err)
		}
	}
}

// Restore puts questions that were open before a restart back in line.
func (r *Router) Restore(questions []*models.Question) {
	for _, q := range questions {
		r.queue.Enqueue(itemFor(q))
	}
}

// Complete is called when a question is solved: it leaves the queue and its
// expert can take new work.
func (r *Router) Complete(questionID string) {
	if item, ok := r.queue.Remove(questionID); ok && item.MatchedTo != "" {
		r.pool.finishJob(item.MatchedTo)
	}
}

func (r *Router) JoinPool(e Expert) { r.pool.Join(e) }

// LeavePool takes an expert offline and hands their open questions to others.
func (r *Router) LeavePool(userID string) {
	r.pool.Leave(userID)
	r.queue.ReleaseExpert(userID)
}

func (r *Router) Experts() []Expert { return r.pool.All() }

func (r *Router) Items() []QueueItem { return r.queue.Items() }

func (r *Router) Stats() QueueStats { return r.queue.Stats() }

// removeOfflineExperts keeps questions from going to people who closed the app.
func (r *Router) removeOfflineExperts() {
	if r.broadcaster == nil {
		return
	}
	gone := r.pool.updatePresence(r.broadcaster.IsOnline, r.grace)
	for _, userID := range gone {
		r.LeavePool(userID)
	}
	if len(gone) > 0 {
		r.broadcaster.Broadcast(models.WSEvent{Type: models.WSEventQueueUpdate})
	}
}

// ProcessQueue tries to match every waiting question once.
func (r *Router) ProcessQueue() []MatchResult {
	r.removeOfflineExperts()

	var results []MatchResult
	for _, item := range r.queue.Items() {
		if item.Status != StatusPending {
			continue
		}
		expert, score, found := r.pool.bestFor(item)
		if !found || !r.queue.MarkMatched(item.QuestionID, expert.UserID) {
			continue
		}
		r.pool.assignJob(expert.UserID)

		match := MatchResult{
			QuestionID:      item.QuestionID,
			QuestionTitle:   item.Title,
			AuthorID:        item.AuthorID,
			ExpertID:        expert.UserID,
			ExpertUsername:  expert.Username,
			Language:        item.Language,
			Difficulty:      item.Difficulty,
			Bounty:          item.Bounty,
			MatchScore:      score,
			EstResponseSecs: estimateResponseTime(item.Difficulty),
			MatchedAt:       time.Now(),
		}
		log.Printf("[Router] Matched question %s with %s (score %.2f)", item.QuestionID, expert.Username, score)
		r.remember(match)
		if r.onMatch != nil {
			r.onMatch(match)
		}
		r.announce(match)
		results = append(results, match)
	}
	return results
}

// announce tells dashboards, the expert and the author about a match.
func (r *Router) announce(match MatchResult) {
	if r.broadcaster == nil {
		return
	}
	r.broadcaster.Broadcast(models.WSEvent{Type: models.WSEventExpertMatched, Payload: match})
	r.broadcaster.SendToUser(match.ExpertID, models.WSEvent{Type: models.WSEventExpertRouted, Payload: match})
	r.broadcaster.SendToUser(match.AuthorID, models.WSEvent{
		Type:    models.WSEventNotification,
		Payload: map[string]any{"kind": "expert_found", "match": match},
	})
}

// AutoMatch processes the queue regularly until Stop is called.
func (r *Router) AutoMatch() {
	ticker := time.NewTicker(matchInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			r.ProcessQueue()
		case <-r.stop:
			return
		}
	}
}

func (r *Router) Stop() { close(r.stop) }

func (r *Router) remember(match MatchResult) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.history = append(r.history, match)
	r.history = r.history[max(0, len(r.history)-maxHistory):]
}

// History returns up to limit of the most recent matches, oldest first.
func (r *Router) History(limit int) []MatchResult {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]MatchResult{}, r.history[max(0, len(r.history)-limit):]...)
}

// MatchesToday returns the number of matches made since midnight.
func (r *Router) MatchesToday() int {
	year, month, day := time.Now().Date()
	midnight := time.Date(year, month, day, 0, 0, 0, 0, time.Local)
	count := 0
	for _, match := range r.History(maxHistory) {
		if !match.MatchedAt.Before(midnight) {
			count++
		}
	}
	return count
}

// RedisStats returns the length of each Redis Stream, or nil without Redis.
func (r *Router) RedisStats() map[string]int64 {
	if r.redis == nil {
		return nil
	}
	return r.redis.GetStreamStats()
}

// estimateResponseTime returns a rough response time in seconds.
func estimateResponseTime(difficulty string) int {
	switch difficulty {
	case "easy":
		return 5 * 60
	case "hard":
		return 15 * 60
	case "expert":
		return 20 * 60
	default:
		return 10 * 60
	}
}
