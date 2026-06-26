package queue

import (
	"log"
	"sync"
	"time"

	"github.com/elocode/backend/internal/matchmaker"
	"github.com/elocode/backend/internal/models"
)

// Broadcaster is the subset of the WebSocket hub the router needs to push
// real-time matchmaking events. Kept as an interface so the queue package
// does not depend directly on the ws package.
type Broadcaster interface {
	BroadcastEvent(event models.WSEvent)
	SendToUser(userID string, event models.WSEvent)
}

// MatchResult records a completed expert-question match.
type MatchResult struct {
	QuestionID        string    `json:"questionId"`
	ExpertID          string    `json:"expertId"`
	ExpertUsername     string    `json:"expertUsername"`
	MatchScore        float64   `json:"matchScore"`
	EstResponseSecs   int       `json:"estimatedResponseSeconds"`
	MatchedAt         time.Time `json:"matchedAt"`
}

// Router is the main matchmaking routing engine.
type Router struct {
	Queue       *MatchmakerQueue
	Pool        *ExpertPool
	History     []MatchResult
	broadcaster Broadcaster
	mu          sync.RWMutex
	stopCh      chan struct{}
}

// NewRouter creates a Router with fresh queue and pool. The broadcaster is used
// to push real-time match events over WebSocket; it may be nil for tests.
func NewRouter(broadcaster Broadcaster) *Router {
	return &Router{
		Queue:       NewMatchmakerQueue(),
		Pool:        NewExpertPool(),
		History:     make([]MatchResult, 0),
		broadcaster: broadcaster,
		stopCh:      make(chan struct{}),
	}
}

// FindBestMatch returns the best available expert for a queue item, or nil.
func (r *Router) FindBestMatch(item *QueueItem) (*Expert, float64) {
	candidates := r.Pool.GetAvailableExperts(item.Language, item.Difficulty)
	if len(candidates) == 0 {
		return nil, 0
	}

	diffElo := matchmaker.DifficultyToElo(item.Difficulty)

	var best *Expert
	var bestScore float64

	for _, expert := range candidates {
		// Respect minimum Elo requirement
		if item.MinElo > 0 && expert.GlobalElo < item.MinElo {
			continue
		}

		score := matchmaker.ExpertMatchScore(expert.GlobalElo, diffElo)
		if score > bestScore {
			bestScore = score
			best = expert
		}
	}

	return best, bestScore
}

// ProcessQueue iterates pending items and tries to match each one.
// Returns the list of new matches made during this pass.
func (r *Router) ProcessQueue() []MatchResult {
	pending := r.Queue.GetPendingItems()
	var results []MatchResult

	for _, item := range pending {
		expert, score := r.FindBestMatch(item)
		if expert == nil {
			continue
		}

		// Record the match
		if err := r.Queue.MarkMatched(item.QuestionID, expert.UserID); err != nil {
			log.Printf("[Router] failed to mark matched: %v", err)
			continue
		}
		r.Pool.SetBusy(expert.UserID)

		result := MatchResult{
			QuestionID:      item.QuestionID,
			ExpertID:        expert.UserID,
			ExpertUsername:   expert.Username,
			MatchScore:      score,
			EstResponseSecs: estimateResponseTime(item.Difficulty),
			MatchedAt:       time.Now(),
		}

		r.mu.Lock()
		r.History = append(r.History, result)
		r.mu.Unlock()

		results = append(results, result)
		log.Printf("[Router] matched question=%s to expert=%s (score=%.2f)",
			item.QuestionID, expert.UserID, score)

		r.broadcastMatch(item, result)
	}

	return results
}

// broadcastMatch pushes real-time events for a completed match: a global
// queue/match update for dashboards, plus a direct notification to the
// matched expert.
func (r *Router) broadcastMatch(item *QueueItem, result MatchResult) {
	if r.broadcaster == nil {
		return
	}

	r.broadcaster.BroadcastEvent(models.WSEvent{
		Type:    models.WSEventExpertMatched,
		Payload: result,
	})

	r.broadcaster.SendToUser(result.ExpertID, models.WSEvent{
		Type: models.WSEventNotification,
		Payload: map[string]interface{}{
			"kind":            "matched",
			"questionId":      item.QuestionID,
			"language":        item.Language,
			"difficulty":      item.Difficulty,
			"bounty":          item.Bounty,
			"matchScore":      result.MatchScore,
			"estResponseSecs": result.EstResponseSecs,
			"message":         "You've been matched to a new question",
		},
	})
}

// AutoMatch starts a background goroutine that runs ProcessQueue every 5 seconds.
func (r *Router) AutoMatch() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	log.Println("[Router] AutoMatch started (interval=5s)")
	for {
		select {
		case <-ticker.C:
			results := r.ProcessQueue()
			if len(results) > 0 {
				log.Printf("[Router] AutoMatch pass: %d new matches", len(results))
			}
		case <-r.stopCh:
			log.Println("[Router] AutoMatch stopped")
			return
		}
	}
}

// Stop signals the AutoMatch goroutine to exit.
func (r *Router) Stop() {
	close(r.stopCh)
}

// GetHistory returns a copy of the match history.
func (r *Router) GetHistory() []MatchResult {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]MatchResult, len(r.History))
	copy(out, r.History)
	return out
}

// MatchesToday returns the number of matches recorded on the current calendar day.
func (r *Router) MatchesToday() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ty, tm, td := time.Now().Date()
	count := 0
	for _, m := range r.History {
		y, mo, d := m.MatchedAt.Date()
		if y == ty && mo == tm && d == td {
			count++
		}
	}
	return count
}

// estimateResponseTime returns an estimated response time in seconds based on difficulty.
func estimateResponseTime(difficulty string) int {
	switch difficulty {
	case "easy":
		return 300 // 5 min
	case "medium":
		return 600 // 10 min
	case "hard":
		return 900 // 15 min
	case "expert":
		return 1200 // 20 min
	default:
		return 600
	}
}
