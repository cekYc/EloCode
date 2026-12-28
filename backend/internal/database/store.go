// Package database stores users, questions, answers and ratings, either in
// PostgreSQL or in memory. Both stores apply the same rules (see rules.go).
package database

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/elocode/backend/internal/models"
)

// Why the store turned a request down. Check with errors.Is.
var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict")
	ErrForbidden = errors.New("forbidden")
	ErrInvalid   = errors.New("invalid")
)

// RuleError is a rejected request. Its message is written for the user.
type RuleError struct {
	Kind    error
	Message string
}

func (e *RuleError) Error() string { return e.Message }
func (e *RuleError) Unwrap() error { return e.Kind }

func reject(kind error, format string, args ...any) error {
	return &RuleError{Kind: kind, Message: fmt.Sprintf(format, args...)}
}

type QuestionFilter struct {
	Language string // empty: all
	Status   string // empty: all
	Page     int    // 1-based
	PerPage  int
}

// AcceptOutcome describes the rewards applied when an answer is accepted.
type AcceptOutcome struct {
	SolverID      string `json:"solverId"`
	Language      string `json:"language"`
	OldElo        int    `json:"oldElo"`
	NewElo        int    `json:"newElo"`
	EloDelta      int    `json:"eloDelta"`
	BountyAwarded int    `json:"bountyAwarded"`
	QuestionID    string `json:"questionId"`
	AnswerID      string `json:"answerId"`
}

// Store is implemented by PostgresStore and MemoryStore. Returned values are
// copies: changing them does not change what is stored.
type Store interface {
	CreateUser(username, email, passwordHash string) (*models.User, error)
	GetUserByID(id string) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)

	// CreateQuestion fills in the generated fields and takes the bounty from the
	// author's balance until an answer is accepted.
	CreateQuestion(q *models.Question) error
	GetQuestion(id string) (*models.Question, error)
	ListQuestions(filter QuestionFilter) (*models.QuestionPage, error)
	RecordView(questionID string) error
	AssignExpert(questionID, expertID string, at time.Time) error

	CreateAnswer(a *models.Answer) error
	// AcceptAnswer returns the ID of the solved question and the solver's reward,
	// which is nil when authors accept their own answer.
	AcceptAnswer(answerID, userID string) (questionID string, reward *AcceptOutcome, err error)
	// VoteAnswer records one vote per user; repeating a vote withdraws it.
	VoteAnswer(answerID, userID string, upvote bool) (*models.VoteResult, error)

	GetLeaderboard(language string, limit int) ([]models.LeaderboardEntry, error)
	GetEloHistory(userID string) ([]models.EloChange, error) // newest first
	GetStats() (*models.PlatformStats, error)
}

// Open connects to PostgreSQL, or falls back to memory when no URL is given or
// the database cannot be reached. The second result names the storage in use.
func Open(databaseURL string) (Store, string) {
	if databaseURL == "" {
		log.Println("[Store] DATABASE_URL is not set: keeping data in memory only")
		return NewMemoryStore(), "memory"
	}
	store, err := NewPostgresStore(databaseURL)
	if err != nil {
		log.Printf("[Store] WARNING: PostgreSQL is unavailable, data will be LOST on restart: %v", err)
		return NewMemoryStore(), "memory"
	}
	log.Println("[Store] Connected to PostgreSQL")
	return store, "postgres"
}
