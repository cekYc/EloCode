package database

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/elocode/backend/internal/matchmaker"
	"github.com/elocode/backend/internal/models"
	"github.com/google/uuid"
)

// The rules both stores share. They only change the values they are given;
// loading, locking and saving is up to the store.

const (
	startingTokens = 500 // balance of every new account
	fullEloViews   = 15  // views after which a question counts as widely seen
)

func newUser(username, email, passwordHash string) *models.User {
	now := time.Now()
	u := &models.User{
		ID:           uuid.NewString(),
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		AvatarURL:    fmt.Sprintf("https://api.dicebear.com/9.x/identicon/svg?seed=%s", username),
		EloRatings:   make(map[string]int),
		GlobalElo:    matchmaker.DefaultElo,
		Tokens:       startingTokens,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	refreshRank(u)
	return u
}

func refreshRank(u *models.User) {
	u.Rank, u.Division = models.RankFor(u.GlobalElo)
	u.RankLabel = models.RankLabel(u.GlobalElo)
}

// setElo updates one language rating and everything derived from it. The global
// rating is the average of all language ratings.
func setElo(u *models.User, language string, elo int) {
	u.EloRatings[language] = elo
	total := 0
	for _, rating := range u.EloRatings {
		total += rating
	}
	u.GlobalElo = total / len(u.EloRatings)
	refreshRank(u)
	u.UpdatedAt = time.Now()
}

func minEloFor(difficulty models.DifficultyLevel) int {
	switch difficulty {
	case models.DiffMedium:
		return 1200
	case models.DiffHard:
		return 1600
	case models.DiffExpert:
		return 2000
	default:
		return 0
	}
}

// openQuestion moves the bounty out of the author's balance and fills in the
// fields the server decides.
func openQuestion(author *models.User, q *models.Question) error {
	if q.Bounty < 0 {
		return reject(ErrInvalid, "bounty cannot be negative")
	}
	if author.Tokens < q.Bounty {
		return reject(ErrInvalid, "insufficient balance: bounty of %d exceeds your %d tokens", q.Bounty, author.Tokens)
	}
	author.Tokens -= q.Bounty
	author.Stats.QuestionsAsked++

	now := time.Now()
	q.ID = uuid.NewString()
	q.Status = models.StatusOpen
	q.MinElo = minEloFor(q.Difficulty)
	q.ViewCount, q.AnswerCount = 0, 0
	q.CreatedAt, q.UpdatedAt = now, now
	if q.Tags == nil {
		q.Tags = []string{}
	}
	return nil
}

func checkCanAnswer(q *models.Question) error {
	if q.Status != models.StatusOpen {
		return reject(ErrConflict, "this question is no longer open")
	}
	return nil
}

func checkCanAccept(q *models.Question, userID string) error {
	if q.AuthorID != userID {
		return reject(ErrForbidden, "only the question author can accept answers")
	}
	if q.Status == models.StatusSolved {
		return reject(ErrConflict, "question already solved")
	}
	return nil
}

// acceptFacts is what the anti-farming rules need to know about an acceptance.
type acceptFacts struct {
	PriorPairSolves int // earlier accepted answers between this asker and solver
	Answerers       int // distinct people who answered the question
	NetVotes        int // votes on the accepted answer
	Views           int
}

// eloFactor scales a reward down when it looks like two accounts trading wins:
// each repeat between the same pair is worth less, and a question nobody else
// engaged with is worth half.
func (f acceptFacts) eloFactor() float64 {
	factor := 1 / float64(1+f.PriorPairSolves)
	if f.Answerers < 2 && f.NetVotes < 1 && f.Views < fullEloViews {
		factor /= 2
	}
	return factor
}

// rewardSolver pays out the bounty and updates the solver's rating.
func rewardSolver(solver *models.User, q *models.Question, answerID string, facts acceptFacts) *AcceptOutcome {
	oldElo, rated := solver.EloRatings[q.Language]
	if !rated {
		oldElo = matchmaker.DefaultElo
	}
	full := matchmaker.CalculateEloChange(
		oldElo, matchmaker.DifficultyToElo(string(q.Difficulty)), 1.0, solver.Stats.QuestionsSolved)
	delta := int(math.Round(float64(full) * facts.eloFactor()))

	setElo(solver, q.Language, oldElo+delta)
	solver.Stats.QuestionsSolved++
	solver.Stats.BountyEarned += q.Bounty
	solver.Tokens += q.Bounty

	return &AcceptOutcome{
		SolverID:      solver.ID,
		Language:      q.Language,
		OldElo:        oldElo,
		NewElo:        oldElo + delta,
		EloDelta:      delta,
		BountyAwarded: q.Bounty,
		QuestionID:    q.ID,
		AnswerID:      answerID,
	}
}

func (o *AcceptOutcome) historyEntry() models.EloChange {
	return models.EloChange{
		ID:        uuid.NewString(),
		UserID:    o.SolverID,
		Language:  o.Language,
		OldElo:    o.OldElo,
		NewElo:    o.NewElo,
		Delta:     o.EloDelta,
		Reason:    "answer_accepted",
		RelatedID: o.QuestionID,
		CreatedAt: time.Now(),
	}
}

// castVote applies a vote on top of the user's previous one (1, -1 or 0) and
// returns the new vote. Repeating the same vote withdraws it.
func castVote(a *models.Answer, userID string, previous int, upvote bool) (int, error) {
	if a.AuthorID == userID {
		return 0, reject(ErrForbidden, "you cannot vote on your own answer")
	}
	vote := -1
	if upvote {
		vote = 1
	}
	if vote == previous {
		vote = 0
	}
	count := func(value, by int) {
		switch value {
		case 1:
			a.Upvotes += by
		case -1:
			a.Downvotes += by
		}
	}
	count(previous, -1)
	count(vote, 1)
	return vote, nil
}

// sortAnswers puts the accepted answer first, then the best voted, then the oldest.
func sortAnswers(answers []models.Answer) {
	sort.SliceStable(answers, func(i, j int) bool {
		a, b := answers[i], answers[j]
		if a.IsAccepted != b.IsAccepted {
			return a.IsAccepted
		}
		if x, y := a.Upvotes-a.Downvotes, b.Upvotes-b.Downvotes; x != y {
			return x > y
		}
		return a.CreatedAt.Before(b.CreatedAt)
	})
}

func isGlobal(language string) bool {
	return language == "" || language == "global"
}

// leaderboard turns users that are already in ranking order into entries.
func leaderboard(ranked []*models.User, language string) []models.LeaderboardEntry {
	entries := make([]models.LeaderboardEntry, len(ranked))
	for i, u := range ranked {
		elo := u.GlobalElo
		if !isGlobal(language) {
			elo = u.EloRatings[language]
		}
		tier, division := models.RankFor(elo)
		entries[i] = models.LeaderboardEntry{
			Rank:     i + 1,
			User:     u.Public(),
			Elo:      elo,
			Language: language,
			Tier:     tier,
			Division: division,
			Label:    models.RankLabel(elo),
		}
	}
	return entries
}

func questionPage(data []*models.Question, total int, f QuestionFilter) *models.QuestionPage {
	return &models.QuestionPage{
		Data:       data,
		Total:      total,
		Page:       f.Page,
		PerPage:    f.PerPage,
		TotalPages: (total + f.PerPage - 1) / f.PerPage,
	}
}
