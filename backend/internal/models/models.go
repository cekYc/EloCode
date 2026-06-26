package models

import (
	"time"
)

// --- Elo Rank Tiers ---
type RankTier string

const (
	RankIron     RankTier = "Iron"
	RankBronze   RankTier = "Bronze"
	RankSilver   RankTier = "Silver"
	RankGold     RankTier = "Gold"
	RankPlatinum RankTier = "Platinum"
	RankDiamond  RankTier = "Diamond"
	RankRadiant  RankTier = "Radiant"
)

func GetRankTier(elo int) RankTier {
	switch {
	case elo >= 2400:
		return RankRadiant
	case elo >= 2000:
		return RankDiamond
	case elo >= 1700:
		return RankPlatinum
	case elo >= 1400:
		return RankGold
	case elo >= 1100:
		return RankSilver
	case elo >= 800:
		return RankBronze
	default:
		return RankIron
	}
}

// --- User ---
type User struct {
	ID           string            `json:"id"`
	Username     string            `json:"username"`
	Email        string            `json:"email,omitempty"`
	PasswordHash string            `json:"-"`
	AvatarURL    string            `json:"avatarUrl"`
	Bio          string            `json:"bio"`
	EloRatings   map[string]int    `json:"eloRatings"`   // language -> elo score
	GlobalElo    int               `json:"globalElo"`
	Rank         RankTier          `json:"rank"`
	Stats        UserStats         `json:"stats"`
	CreatedAt    time.Time         `json:"createdAt"`
	UpdatedAt    time.Time         `json:"updatedAt"`
}

type UserStats struct {
	QuestionsSolved  int     `json:"questionsSolved"`
	QuestionsAsked   int     `json:"questionsAsked"`
	AcceptRate       float64 `json:"acceptRate"`
	AvgResponseTime  int     `json:"avgResponseTime"` // seconds
	Streak           int     `json:"streak"`
	BountyEarned     int     `json:"bountyEarned"`
}

// --- Question ---
type QuestionStatus string

const (
	StatusOpen     QuestionStatus = "open"
	StatusSolved   QuestionStatus = "solved"
	StatusExpired  QuestionStatus = "expired"
	StatusClosed   QuestionStatus = "closed"
)

type DifficultyLevel string

const (
	DiffEasy   DifficultyLevel = "easy"
	DiffMedium DifficultyLevel = "medium"
	DiffHard   DifficultyLevel = "hard"
	DiffExpert DifficultyLevel = "expert"
)

type Question struct {
	ID            string          `json:"id"`
	AuthorID      string          `json:"authorId"`
	Author        *User           `json:"author,omitempty"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	Code          string          `json:"code"`
	AnonymizedCode string         `json:"anonymizedCode,omitempty"`
	Language      string          `json:"language"`
	Tags          []string        `json:"tags"`
	Difficulty    DifficultyLevel `json:"difficulty"`
	MinElo        int             `json:"minElo"`
	Status        QuestionStatus  `json:"status"`
	Bounty        int             `json:"bounty"`
	AnswerCount   int             `json:"answerCount"`
	ViewCount     int             `json:"viewCount"`
	Answers       []Answer        `json:"answers,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
	ExpiresAt     *time.Time      `json:"expiresAt,omitempty"`
}

// --- Answer ---
type Answer struct {
	ID           string    `json:"id"`
	QuestionID   string    `json:"questionId"`
	AuthorID     string    `json:"authorId"`
	Author       *User     `json:"author,omitempty"`
	Code         string    `json:"code"`
	Explanation  string    `json:"explanation"`
	IsAccepted   bool      `json:"isAccepted"`
	Upvotes      int       `json:"upvotes"`
	Downvotes    int       `json:"downvotes"`
	EloAwarded   int       `json:"eloAwarded"`
	CreatedAt    time.Time `json:"createdAt"`
}

// --- Elo History ---
type EloChange struct {
	ID         string    `json:"id"`
	UserID     string    `json:"userId"`
	Language   string    `json:"language"`
	OldElo     int       `json:"oldElo"`
	NewElo     int       `json:"newElo"`
	Delta      int       `json:"delta"`
	Reason     string    `json:"reason"` // "answer_accepted", "question_solved", etc.
	RelatedID  string    `json:"relatedId"`
	CreatedAt  time.Time `json:"createdAt"`
}

// --- Leaderboard Entry ---
type LeaderboardEntry struct {
	Rank     int      `json:"rank"`
	User     *User    `json:"user"`
	Elo      int      `json:"elo"`
	Language string   `json:"language"`
	Tier     RankTier `json:"tier"`
}

// --- WebSocket Events ---
type WSEventType string

const (
	WSEventNewQuestion    WSEventType = "new_question"
	WSEventNewAnswer      WSEventType = "new_answer"
	WSEventAnswerAccepted WSEventType = "answer_accepted"
	WSEventEloUpdate      WSEventType = "elo_update"
	WSEventNotification   WSEventType = "notification"
	WSEventExpertMatched  WSEventType = "expert_matched"
	WSEventQueueUpdate    WSEventType = "queue_update"
)

type WSEvent struct {
	Type    WSEventType `json:"type"`
	Payload interface{} `json:"payload"`
}

// --- API Request/Response ---
type CreateQuestionReq struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Code        string          `json:"code"`
	Language    string          `json:"language"`
	Tags        []string        `json:"tags"`
	Difficulty  DifficultyLevel `json:"difficulty"`
	Bounty      int             `json:"bounty"`
}

type CreateAnswerReq struct {
	Code        string `json:"code"`
	Explanation string `json:"explanation"`
}

type RegisterReq struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	PerPage    int         `json:"perPage"`
	TotalPages int         `json:"totalPages"`
}
