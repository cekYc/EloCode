package queue

import (
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/elocode/backend/internal/matchmaker"
)

// Expert is someone who is online and willing to take questions.
type Expert struct {
	UserID     string         `json:"userId"`
	Username   string         `json:"username"`
	Languages  []string       `json:"languages"`
	Ratings    map[string]int `json:"-"` // language -> Elo
	GlobalElo  int            `json:"globalElo"`
	Available  bool           `json:"available"`
	ActiveJobs int            `json:"activeJobs"`
	JoinedAt   time.Time      `json:"joinedAt"`

	online   bool
	lastSeen time.Time
}

// eloIn is the expert's rating for a language, or their global rating while they
// have not been rated in it.
func (e Expert) eloIn(language string) int {
	if elo, ok := e.Ratings[language]; ok {
		return elo
	}
	return e.GlobalElo
}

// ExpertPool is a thread-safe registry of online experts.
type ExpertPool struct {
	mu      sync.RWMutex
	experts map[string]*Expert
}

func NewExpertPool() *ExpertPool {
	return &ExpertPool{experts: make(map[string]*Expert)}
}

// Join adds an expert, or updates their languages and ratings. Work they already
// have is kept.
func (p *ExpertPool) Join(e Expert) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e.JoinedAt = time.Now()
	e.Available, e.ActiveJobs = true, 0
	e.online, e.lastSeen = true, e.JoinedAt
	if existing, ok := p.experts[e.UserID]; ok {
		e.JoinedAt, e.Available, e.ActiveJobs = existing.JoinedAt, existing.Available, existing.ActiveJobs
	}
	p.experts[e.UserID] = &e
}

func (p *ExpertPool) Leave(userID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.experts, userID)
}

// updatePresence records who is connected right now and returns the experts who
// have been gone for longer than grace.
func (p *ExpertPool) updatePresence(isOnline func(userID string) bool, grace time.Duration) (gone []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	for id, e := range p.experts {
		if e.online = isOnline(id); e.online {
			e.lastSeen = now
		} else if now.Sub(e.lastSeen) > grace {
			gone = append(gone, id)
		}
	}
	return gone
}

func (p *ExpertPool) assignJob(userID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e, ok := p.experts[userID]; ok {
		e.Available = false
		e.ActiveJobs++
	}
}

func (p *ExpertPool) finishJob(userID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e, ok := p.experts[userID]; ok && e.ActiveJobs > 0 {
		e.ActiveJobs--
		e.Available = e.ActiveJobs == 0
	}
}

// bestFor returns the best available expert for a question and their match score.
func (p *ExpertPool) bestFor(item QueueItem) (best Expert, score float64, found bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	target := matchmaker.DifficultyToElo(item.Difficulty)
	for _, e := range p.experts {
		elo := e.eloIn(item.Language)
		if !e.Available || !e.online || e.UserID == item.AuthorID || elo < item.MinElo || !slices.Contains(e.Languages, item.Language) {
			continue
		}
		if s := matchmaker.ExpertMatchScore(elo, target); s > score {
			best, score, found = *e, s, true
		}
	}
	return best, score, found
}

// All returns a snapshot of the pool, highest rated first.
func (p *ExpertPool) All() []Expert {
	p.mu.RLock()
	defer p.mu.RUnlock()
	list := make([]Expert, 0, len(p.experts))
	for _, e := range p.experts {
		list = append(list, *e)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].GlobalElo != list[j].GlobalElo {
			return list[i].GlobalElo > list[j].GlobalElo
		}
		return list[i].Username < list[j].Username
	})
	return list
}
