package database

import "github.com/elocode/backend/internal/models"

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

// Store defines the persistent and in-memory storage operations for EloCode.
type Store interface {
	CreateUser(username, email, passwordHash string) (*models.User, error)
	GetUserByID(id string) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	GetAllUsers() []*models.User
	UpdateUserElo(userID, language string, newElo, delta int, reason, relatedID string) error

	CreateQuestion(q *models.Question) error
	GetQuestionByID(id string) (*models.Question, error)
	GetQuestions(language, status string, page, perPage int) (*models.PaginatedResponse, error)

	CreateAnswer(a *models.Answer) error
	AcceptAnswer(answerID, userID string) (*AcceptOutcome, error)
	VoteAnswer(answerID string, upvote bool) error

	GetLeaderboard(language string, limit int) []models.LeaderboardEntry
	GetEloHistory(userID string) []models.EloChange
	UserToJSON(u *models.User) ([]byte, error)
}
