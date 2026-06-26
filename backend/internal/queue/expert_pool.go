package queue

import (
	"sort"
	"sync"
	"time"

	"github.com/elocode/backend/internal/matchmaker"
)

// Expert represents an online expert available for matching.
type Expert struct {
	UserID     string   `json:"userId"`
	Username   string   `json:"username"`
	Languages  []string `json:"languages"`
	GlobalElo  int      `json:"globalElo"`
	Available  bool     `json:"available"`
	ActiveJobs int      `json:"activeJobs"`
	JoinedAt   time.Time `json:"joinedAt"`
}

// ExpertPool is a thread-safe registry of online experts.
type ExpertPool struct {
	experts map[string]*Expert
	mu      sync.RWMutex
}

// NewExpertPool creates a new empty pool.
func NewExpertPool() *ExpertPool {
	return &ExpertPool{
		experts: make(map[string]*Expert),
	}
}

// RegisterExpert adds or updates an expert in the pool.
func (p *ExpertPool) RegisterExpert(userID, username string, languages []string, elo int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.experts[userID] = &Expert{
		UserID:    userID,
		Username:  username,
		Languages: languages,
		GlobalElo: elo,
		Available: true,
		JoinedAt:  time.Now(),
	}
}

// UnregisterExpert removes an expert from the pool.
func (p *ExpertPool) UnregisterExpert(userID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	delete(p.experts, userID)
}

// SetBusy marks an expert as unavailable and increments active jobs.
func (p *ExpertPool) SetBusy(userID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if e, ok := p.experts[userID]; ok {
		e.Available = false
		e.ActiveJobs++
	}
}

// SetAvailable marks an expert as available and decrements active jobs.
func (p *ExpertPool) SetAvailable(userID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if e, ok := p.experts[userID]; ok {
		e.Available = true
		if e.ActiveJobs > 0 {
			e.ActiveJobs--
		}
	}
}

// expertScore bundles an expert with their computed match score.
type expertScore struct {
	Expert *Expert
	Score  float64
}

// GetAvailableExperts returns experts that know the language and are available,
// sorted by match score descending using the matchmaker engine.
func (p *ExpertPool) GetAvailableExperts(language, difficulty string) []*Expert {
	p.mu.RLock()
	defer p.mu.RUnlock()

	diffElo := matchmaker.DifficultyToElo(difficulty)
	scored := make([]expertScore, 0)

	for _, e := range p.experts {
		if !e.Available {
			continue
		}
		if !hasLanguage(e.Languages, language) {
			continue
		}
		score := matchmaker.ExpertMatchScore(e.GlobalElo, diffElo)
		scored = append(scored, expertScore{Expert: e, Score: score})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	result := make([]*Expert, len(scored))
	for i, s := range scored {
		result[i] = s.Expert
	}
	return result
}

// GetAllExperts returns a snapshot of every expert in the pool.
func (p *ExpertPool) GetAllExperts() []*Expert {
	p.mu.RLock()
	defer p.mu.RUnlock()

	list := make([]*Expert, 0, len(p.experts))
	for _, e := range p.experts {
		list = append(list, e)
	}
	return list
}

// Count returns the total number of registered experts.
func (p *ExpertPool) Count() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.experts)
}

func hasLanguage(langs []string, target string) bool {
	for _, l := range langs {
		if l == target {
			return true
		}
	}
	return false
}
