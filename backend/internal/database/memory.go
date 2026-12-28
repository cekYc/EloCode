package database

import (
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/elocode/backend/internal/models"
	"github.com/google/uuid"
)

// MemoryStore keeps everything in memory, for development and as a fallback.
type MemoryStore struct {
	mu         sync.RWMutex
	users      map[string]*models.User
	questions  map[string]*models.Question
	answers    map[string]*models.Answer
	votes      map[string]map[string]int // answer ID -> user ID -> 1 or -1
	eloHistory []models.EloChange
}

// NewMemoryStore returns a store filled with demo data.
func NewMemoryStore() *MemoryStore {
	s := newEmptyMemoryStore()
	s.seedDemoData()
	return s
}

func newEmptyMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:     make(map[string]*models.User),
		questions: make(map[string]*models.Question),
		answers:   make(map[string]*models.Answer),
		votes:     make(map[string]map[string]int),
	}
}

// --- Copies: nothing the store owns is ever handed out, since callers read
// their values (and encode them as JSON) without holding the lock. ---

func copyUser(u *models.User) *models.User {
	if u == nil {
		return nil
	}
	c := *u
	c.EloRatings = maps.Clone(u.EloRatings)
	return &c
}

// copyQuestion also attaches the author and matched expert. Callers must hold mu.
func (s *MemoryStore) copyQuestion(q *models.Question) *models.Question {
	c := *q
	c.Tags = slices.Clone(q.Tags)
	c.Author = copyUser(s.users[q.AuthorID])
	c.MatchedExpert = copyUser(s.users[q.MatchedExpertID])
	return &c
}

// --- Users ---

func (s *MemoryStore) CreateUser(username, email, passwordHash string) (*models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, u := range s.users {
		if strings.EqualFold(u.Email, email) {
			return nil, reject(ErrConflict, "email already registered")
		}
		if strings.EqualFold(u.Username, username) {
			return nil, reject(ErrConflict, "username already taken")
		}
	}
	u := newUser(username, email, passwordHash)
	s.users[u.ID] = u
	return copyUser(u), nil
}

func (s *MemoryStore) GetUserByID(id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if u, ok := s.users[id]; ok {
		return copyUser(u), nil
	}
	return nil, reject(ErrNotFound, "user not found")
}

func (s *MemoryStore) GetUserByEmail(email string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if strings.EqualFold(u.Email, email) {
			return copyUser(u), nil
		}
	}
	return nil, reject(ErrNotFound, "user not found")
}

// --- Questions ---

func (s *MemoryStore) CreateQuestion(q *models.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	author, ok := s.users[q.AuthorID]
	if !ok {
		return reject(ErrNotFound, "author not found")
	}
	if err := openQuestion(author, q); err != nil {
		return err
	}
	stored := *q
	stored.Tags = slices.Clone(q.Tags)
	s.questions[q.ID] = &stored
	return nil
}

func (s *MemoryStore) GetQuestion(id string) (*models.Question, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stored, ok := s.questions[id]
	if !ok {
		return nil, reject(ErrNotFound, "question not found")
	}
	q := s.copyQuestion(stored)
	q.Answers = []models.Answer{}
	for _, a := range s.answersTo(id) {
		answer := *a
		answer.Author = copyUser(s.users[a.AuthorID])
		q.Answers = append(q.Answers, answer)
	}
	sortAnswers(q.Answers)
	return q, nil
}

// answersTo returns the stored answers to a question. Callers must hold mu.
func (s *MemoryStore) answersTo(questionID string) []*models.Answer {
	var answers []*models.Answer
	for _, a := range s.answers {
		if a.QuestionID == questionID {
			answers = append(answers, a)
		}
	}
	return answers
}

func (s *MemoryStore) ListQuestions(f QuestionFilter) (*models.QuestionPage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	matching := []*models.Question{}
	for _, q := range s.questions {
		if (f.Language == "" || q.Language == f.Language) && (f.Status == "" || string(q.Status) == f.Status) {
			matching = append(matching, q)
		}
	}
	sort.Slice(matching, func(i, j int) bool {
		return matching[i].CreatedAt.After(matching[j].CreatedAt)
	})

	total := len(matching)
	start := min((f.Page-1)*f.PerPage, total)
	page := make([]*models.Question, 0, f.PerPage)
	for _, q := range matching[start:min(start+f.PerPage, total)] {
		page = append(page, s.copyQuestion(q))
	}
	return questionPage(page, total, f), nil
}

func (s *MemoryStore) RecordView(questionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if q, ok := s.questions[questionID]; ok {
		q.ViewCount++
	}
	return nil
}

func (s *MemoryStore) AssignExpert(questionID, expertID string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	q, ok := s.questions[questionID]
	if !ok {
		return reject(ErrNotFound, "question not found")
	}
	q.MatchedExpertID = expertID
	q.MatchedAt = &at
	return nil
}

// --- Answers ---

func (s *MemoryStore) CreateAnswer(a *models.Answer) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	q, ok := s.questions[a.QuestionID]
	if !ok {
		return reject(ErrNotFound, "question not found")
	}
	if err := checkCanAnswer(q); err != nil {
		return err
	}
	a.ID = uuid.NewString()
	a.CreatedAt = time.Now()
	stored := *a
	s.answers[a.ID] = &stored
	q.AnswerCount++
	q.UpdatedAt = a.CreatedAt
	return nil
}

func (s *MemoryStore) AcceptAnswer(answerID, userID string) (string, *AcceptOutcome, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	answer, ok := s.answers[answerID]
	if !ok {
		return "", nil, reject(ErrNotFound, "answer not found")
	}
	q, ok := s.questions[answer.QuestionID]
	if !ok {
		return "", nil, reject(ErrNotFound, "question not found")
	}
	if err := checkCanAccept(q, userID); err != nil {
		return "", nil, err
	}

	facts := s.acceptFacts(q, answer)
	answer.IsAccepted = true
	q.Status = models.StatusSolved
	q.UpdatedAt = time.Now()

	solver, ok := s.users[answer.AuthorID]
	if !ok || solver.ID == q.AuthorID {
		return q.ID, nil, nil
	}
	reward := rewardSolver(solver, q, answerID, facts)
	answer.EloAwarded = reward.EloDelta
	s.eloHistory = append(s.eloHistory, reward.historyEntry())
	return q.ID, reward, nil
}

// acceptFacts must be called before the answer is marked as accepted.
func (s *MemoryStore) acceptFacts(q *models.Question, accepted *models.Answer) acceptFacts {
	facts := acceptFacts{NetVotes: accepted.Upvotes - accepted.Downvotes, Views: q.ViewCount}

	answerers := make(map[string]bool)
	for _, a := range s.answersTo(q.ID) {
		answerers[a.AuthorID] = true
	}
	facts.Answerers = len(answerers)

	for _, a := range s.answers {
		if !a.IsAccepted || a.AuthorID != accepted.AuthorID {
			continue
		}
		if other, ok := s.questions[a.QuestionID]; ok && other.AuthorID == q.AuthorID {
			facts.PriorPairSolves++
		}
	}
	return facts
}

func (s *MemoryStore) VoteAnswer(answerID, userID string, upvote bool) (*models.VoteResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a, ok := s.answers[answerID]
	if !ok {
		return nil, reject(ErrNotFound, "answer not found")
	}
	vote, err := castVote(a, userID, s.votes[answerID][userID], upvote)
	if err != nil {
		return nil, err
	}
	if s.votes[answerID] == nil {
		s.votes[answerID] = make(map[string]int)
	}
	s.votes[answerID][userID] = vote
	return &models.VoteResult{Upvotes: a.Upvotes, Downvotes: a.Downvotes, Vote: vote}, nil
}

// --- Rankings and stats ---

func (s *MemoryStore) GetLeaderboard(language string, limit int) ([]models.LeaderboardEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rating := func(u *models.User) (int, bool) {
		if isGlobal(language) {
			return u.GlobalElo, true
		}
		elo, ok := u.EloRatings[language]
		return elo, ok
	}
	ranked := []*models.User{}
	for _, u := range s.users {
		if _, ok := rating(u); ok {
			ranked = append(ranked, copyUser(u))
		}
	}
	sort.Slice(ranked, func(i, j int) bool {
		a, _ := rating(ranked[i])
		b, _ := rating(ranked[j])
		if a != b {
			return a > b
		}
		return ranked[i].Username < ranked[j].Username
	})
	return leaderboard(ranked[:min(limit, len(ranked))], language), nil
}

func (s *MemoryStore) GetEloHistory(userID string) ([]models.EloChange, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	history := []models.EloChange{}
	for _, h := range s.eloHistory {
		if h.UserID == userID {
			history = append(history, h)
		}
	}
	sort.SliceStable(history, func(i, j int) bool {
		return history[i].CreatedAt.After(history[j].CreatedAt)
	})
	return history, nil
}

func (s *MemoryStore) GetStats() (*models.PlatformStats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := &models.PlatformStats{
		TotalUsers:     len(s.users),
		TotalQuestions: len(s.questions),
		Languages:      make(map[string]int),
	}
	for _, u := range s.users {
		stats.TotalSolved += u.Stats.QuestionsSolved
	}
	for _, q := range s.questions {
		stats.Languages[q.Language]++
	}
	return stats, nil
}
