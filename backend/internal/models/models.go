package models

import (
	"time"
)

// --- Elo Rank Tiers ---
// Six tiers, each progressively harder to reach (the Elo gap to the next tier
// widens as you climb). Every tier except Legend is split into three divisions
// (III lowest → I highest).
type RankTier string

const (
	RankBeginner    RankTier = "Beginner"
	RankCurious     RankTier = "Curious"
	RankParticipant RankTier = "Participant"
	RankDeveloper   RankTier = "Developer"
	RankSenior      RankTier = "Senior"
	RankLegend      RankTier = "Legend"
)

// tierBand is the [Lo, Hi) Elo span of a tier used for division math.
// Legend is open-ended (Hi == 0) and has no divisions.
type tierBand struct {
	Tier RankTier
	Lo   int
	Hi   int
}

// rankBands, ordered low → high. Gaps widen: 300, 400, 500, 600.
var rankBands = []tierBand{
	{RankBeginner, 500, 1000},
	{RankCurious, 1000, 1300},
	{RankParticipant, 1300, 1700},
	{RankDeveloper, 1700, 2200},
	{RankSenior, 2200, 2800},
	{RankLegend, 2800, 0},
}

var divisionRoman = map[int]string{1: "I", 2: "II", 3: "III"}

// RankFor returns the tier and division for an Elo. Division is 1 (I, highest)
// to 3 (III, lowest); it is 0 for Legend, which has no divisions.
func RankFor(elo int) (RankTier, int) {
	for _, b := range rankBands {
		if b.Tier == RankLegend {
			break
		}
		if elo < b.Hi {
			span := b.Hi - b.Lo
			third := span / 3
			pos := elo - b.Lo // may be negative below the band → clamps to III
			switch {
			case pos >= 2*third:
				return b.Tier, 1
			case pos >= third:
				return b.Tier, 2
			default:
				return b.Tier, 3
			}
		}
	}
	return RankLegend, 0
}

// GetRankTier returns just the tier for an Elo.
func GetRankTier(elo int) RankTier {
	t, _ := RankFor(elo)
	return t
}

// GetRankDivision returns just the division (0 for Legend).
func GetRankDivision(elo int) int {
	_, d := RankFor(elo)
	return d
}

// RankLabel returns a display label such as "Curious II" or "Legend".
func RankLabel(elo int) string {
	t, d := RankFor(elo)
	if d == 0 {
		return string(t)
	}
	return string(t) + " " + divisionRoman[d]
}

// --- User ---
type User struct {
	ID           string         `json:"id"`
	Username     string         `json:"username"`
	Email        string         `json:"email,omitempty"`
	PasswordHash string         `json:"-"`
	AvatarURL    string         `json:"avatarUrl"`
	Bio          string         `json:"bio"`
	EloRatings   map[string]int `json:"eloRatings"` // language -> elo score
	GlobalElo    int            `json:"globalElo"`
	Tokens       int            `json:"tokens"` // spendable bounty balance
	Rank         RankTier       `json:"rank"`
	Division     int            `json:"division"`  // 1=I (highest) … 3=III; 0 for Legend
	RankLabel    string         `json:"rankLabel"` // e.g. "Curious II"
	Stats        UserStats      `json:"stats"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
}

type UserStats struct {
	QuestionsSolved int     `json:"questionsSolved"`
	QuestionsAsked  int     `json:"questionsAsked"`
	AcceptRate      float64 `json:"acceptRate"`
	AvgResponseTime int     `json:"avgResponseTime"` // seconds
	Streak          int     `json:"streak"`
	BountyEarned    int     `json:"bountyEarned"`
}

// --- Question ---
type QuestionStatus string

const (
	StatusOpen    QuestionStatus = "open"
	StatusSolved  QuestionStatus = "solved"
	StatusExpired QuestionStatus = "expired"
	StatusClosed  QuestionStatus = "closed"
)

type DifficultyLevel string

const (
	DiffEasy   DifficultyLevel = "easy"
	DiffMedium DifficultyLevel = "medium"
	DiffHard   DifficultyLevel = "hard"
	DiffExpert DifficultyLevel = "expert"
)

type Question struct {
	ID             string          `json:"id"`
	AuthorID       string          `json:"authorId"`
	Author         *User           `json:"author,omitempty"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	Code           string          `json:"code"`
	AnonymizedCode string          `json:"anonymizedCode,omitempty"`
	Language       string          `json:"language"`
	Tags           []string        `json:"tags"`
	Difficulty     DifficultyLevel `json:"difficulty"`
	MinElo         int             `json:"minElo"`
	Status         QuestionStatus  `json:"status"`
	Bounty         int             `json:"bounty"`
	AnswerCount    int             `json:"answerCount"`
	ViewCount      int             `json:"viewCount"`
	Answers        []Answer        `json:"answers,omitempty"`
	MatchedExpertID string         `json:"matchedExpertId,omitempty"`
	MatchedAt      *time.Time      `json:"matchedAt,omitempty"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
	ExpiresAt      *time.Time      `json:"expiresAt,omitempty"`
}

// --- Answer ---
type Answer struct {
	ID          string    `json:"id"`
	QuestionID  string    `json:"questionId"`
	AuthorID    string    `json:"authorId"`
	Author      *User     `json:"author,omitempty"`
	Code        string    `json:"code"`
	Explanation string    `json:"explanation"`
	IsAccepted  bool      `json:"isAccepted"`
	Upvotes     int       `json:"upvotes"`
	Downvotes   int       `json:"downvotes"`
	EloAwarded  int       `json:"eloAwarded"`
	CreatedAt   time.Time `json:"createdAt"`
}

// --- Elo History ---
type EloChange struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Language  string    `json:"language"`
	OldElo    int       `json:"oldElo"`
	NewElo    int       `json:"newElo"`
	Delta     int       `json:"delta"`
	Reason    string    `json:"reason"` // "answer_accepted", "question_solved", etc.
	RelatedID string    `json:"relatedId"`
	CreatedAt time.Time `json:"createdAt"`
}

// --- Leaderboard Entry ---
type LeaderboardEntry struct {
	Rank     int      `json:"rank"`
	User     *User    `json:"user"`
	Elo      int      `json:"elo"`
	Language string   `json:"language"`
	Tier     RankTier `json:"tier"`
	Division int      `json:"division"`
	Label    string   `json:"label"` // e.g. "Senior I"
}

// --- WebSocket Events ---
type WSEventType string

const (
	WSEventNewQuestion     WSEventType = "new_question"
	WSEventNewAnswer       WSEventType = "new_answer"
	WSEventAnswerAccepted  WSEventType = "answer_accepted"
	WSEventEloUpdate       WSEventType = "elo_update"
	WSEventNotification    WSEventType = "notification"
	WSEventExpertMatched   WSEventType = "expert_matched"
	WSEventQueueUpdate     WSEventType = "queue_update"
	WSEventExpertRouted    WSEventType = "expert_routed"
	WSEventQuestionExpired WSEventType = "question_expired"
	WSEventHeartbeat       WSEventType = "heartbeat"
	WSEventRoomJoin        WSEventType = "room_join"
	WSEventRoomLeave       WSEventType = "room_leave"
	WSEventCodeEdit        WSEventType = "code_edit"
	WSEventCursorMove      WSEventType = "cursor_move"
	WSEventCommentAdd      WSEventType = "comment_add"
	WSEventSandboxRun      WSEventType = "sandbox_run"
)

type WSEvent struct {
	Type    WSEventType `json:"type"`
	RoomID  string      `json:"roomId,omitempty"`
	Payload interface{} `json:"payload"`
}

// --- API Request/Response ---
type CreateQuestionReq struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Code        string   `json:"code"`
	Language    string   `json:"language"`
	Tags        []string `json:"tags"`
	Bounty      int      `json:"bounty"`
	// Difficulty is intentionally omitted — the system assigns it from code
	// structure so it can't be gamed.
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
