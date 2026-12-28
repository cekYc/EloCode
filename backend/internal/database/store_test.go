package database

import (
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/elocode/backend/internal/matchmaker"
	"github.com/elocode/backend/internal/models"
	"github.com/google/uuid"
)

// Every test runs against each store, so the two cannot drift apart. PostgreSQL
// is included when TEST_DATABASE_URL points to a disposable database.
func eachStore(t *testing.T, test func(t *testing.T, s Store)) {
	t.Run("memory", func(t *testing.T) { test(t, newEmptyMemoryStore()) })
	t.Run("postgres", func(t *testing.T) {
		url := os.Getenv("TEST_DATABASE_URL")
		if url == "" {
			t.Skip("TEST_DATABASE_URL is not set")
		}
		s, err := NewPostgresStore(url)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Close)
		ctx, cancel := queryContext()
		defer cancel()
		if _, err := s.pool.Exec(ctx, "TRUNCATE users, questions, answers, elo_history, answer_votes"); err != nil {
			t.Fatal(err)
		}
		test(t, s)
	})
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func addUser(t *testing.T, s Store, name string) *models.User {
	t.Helper()
	return must[*models.User](t)(s.CreateUser(name, name+"@example.com", "hash"))
}

func ask(t *testing.T, s Store, author *models.User, bounty int) *models.Question {
	t.Helper()
	q := &models.Question{AuthorID: author.ID, Title: "t", Code: "raw", AnonymizedCode: "masked", Language: "go", Difficulty: models.DiffMedium, Bounty: bounty}
	if err := s.CreateQuestion(q); err != nil {
		t.Fatal(err)
	}
	return q
}

func answer(t *testing.T, s Store, q *models.Question, author *models.User) *models.Answer {
	t.Helper()
	a := &models.Answer{QuestionID: q.ID, AuthorID: author.ID, Code: "fix"}
	if err := s.CreateAnswer(a); err != nil {
		t.Fatal(err)
	}
	return a
}

func reload(t *testing.T, s Store, u *models.User) *models.User {
	t.Helper()
	return must[*models.User](t)(s.GetUserByID(u.ID))
}

func wantKind(t *testing.T, err, kind error) {
	t.Helper()
	if !errors.Is(err, kind) {
		t.Fatalf("got error %v, want %v", err, kind)
	}
}

func TestAccountsAreUnique(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		ada := addUser(t, s, "ada")
		if ada.Tokens != startingTokens || ada.GlobalElo != matchmaker.DefaultElo || ada.RankLabel == "" {
			t.Fatalf("unexpected new user: %+v", ada)
		}
		_, err := s.CreateUser("other", "ADA@example.com", "h")
		wantKind(t, err, ErrConflict)
		_, err = s.CreateUser("Ada", "new@example.com", "h")
		wantKind(t, err, ErrConflict)

		if got := must[*models.User](t)(s.GetUserByEmail("Ada@Example.com")); got.ID != ada.ID {
			t.Fatal("email lookup must ignore case")
		}
		_, err = s.GetUserByID("missing")
		wantKind(t, err, ErrNotFound)
	})
}

func TestBountyIsTakenAndPaidOut(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker, solver := addUser(t, s, "asker"), addUser(t, s, "solver")

		q := ask(t, s, asker, 200)
		if got := reload(t, s, asker); got.Tokens != 300 || got.Stats.QuestionsAsked != 1 {
			t.Fatalf("asker after asking: %d tokens, %d asked", got.Tokens, got.Stats.QuestionsAsked)
		}

		a := answer(t, s, q, solver)
		questionID, reward, err := s.AcceptAnswer(a.ID, asker.ID)
		if err != nil {
			t.Fatal(err)
		}
		if questionID != q.ID || reward.BountyAwarded != 200 || reward.OldElo != matchmaker.DefaultElo || reward.EloDelta <= 0 {
			t.Fatalf("unexpected reward: %+v", reward)
		}

		got := reload(t, s, solver)
		if got.Tokens != 700 || got.Stats.QuestionsSolved != 1 || got.Stats.BountyEarned != 200 {
			t.Fatalf("solver after acceptance: %+v", got)
		}
		if got.EloRatings["go"] != reward.NewElo || got.GlobalElo != reward.NewElo {
			t.Fatalf("rating was not saved: ratings=%v global=%d want %d", got.EloRatings, got.GlobalElo, reward.NewElo)
		}

		history := must[[]models.EloChange](t)(s.GetEloHistory(solver.ID))
		if len(history) != 1 || history[0].Delta != reward.EloDelta || history[0].RelatedID != q.ID {
			t.Fatalf("unexpected history: %+v", history)
		}
		solved := must[*models.Question](t)(s.GetQuestion(q.ID))
		if solved.Status != models.StatusSolved || !solved.Answers[0].IsAccepted || solved.Answers[0].EloAwarded != reward.EloDelta {
			t.Fatalf("question was not marked as solved: %+v", solved)
		}
	})
}

func TestBountyRules(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker := addUser(t, s, "asker")
		for _, bounty := range []int{-1, startingTokens + 1} {
			q := &models.Question{AuthorID: asker.ID, Title: "t", Language: "go", Bounty: bounty}
			wantKind(t, s.CreateQuestion(q), ErrInvalid)
		}
		if got := reload(t, s, asker); got.Tokens != startingTokens || got.Stats.QuestionsAsked != 0 {
			t.Fatalf("a rejected question must not change the author: %+v", got)
		}
	})
}

func TestBalanceCannotBeSpentTwice(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker := addUser(t, s, "asker")
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				_ = s.CreateQuestion(&models.Question{AuthorID: asker.ID, Title: "t", Language: "go", Bounty: 200})
			})
		}
		wg.Wait()

		page := must[*models.QuestionPage](t)(s.ListQuestions(QuestionFilter{Page: 1, PerPage: 50}))
		if got := reload(t, s, asker); got.Tokens != 100 || page.Total != 2 {
			t.Fatalf("500 tokens paid for %d questions of 200, %d left", page.Total, got.Tokens)
		}
	})
}

func TestOnlyOneAnswerIsRewarded(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker, solver := addUser(t, s, "asker"), addUser(t, s, "solver")
		q := ask(t, s, asker, 100)
		first, second := answer(t, s, q, solver), answer(t, s, q, solver)

		_, _, err := s.AcceptAnswer(first.ID, solver.ID)
		wantKind(t, err, ErrForbidden)

		var wg sync.WaitGroup
		for _, a := range []*models.Answer{first, second, first, second} {
			wg.Go(func() { _, _, _ = s.AcceptAnswer(a.ID, asker.ID) })
		}
		wg.Wait()
		if got := reload(t, s, solver); got.Tokens != startingTokens+100 || got.Stats.QuestionsSolved != 1 {
			t.Fatalf("bounty was paid more than once: %+v", got)
		}
		_, _, err = s.AcceptAnswer(second.ID, asker.ID)
		wantKind(t, err, ErrConflict)
		wantKind(t, s.CreateAnswer(&models.Answer{QuestionID: q.ID, AuthorID: solver.ID}), ErrConflict)
		wantKind(t, s.CreateAnswer(&models.Answer{QuestionID: uuid.NewString(), AuthorID: solver.ID}), ErrNotFound)
	})
}

func TestSolvingYourOwnQuestionEarnsNothing(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker := addUser(t, s, "asker")
		q := ask(t, s, asker, 0)
		questionID, reward, err := s.AcceptAnswer(answer(t, s, q, asker).ID, asker.ID)
		if err != nil || reward != nil || questionID != q.ID {
			t.Fatalf("got %q, %+v, %v", questionID, reward, err)
		}
		if got := reload(t, s, asker); len(got.EloRatings) != 0 {
			t.Fatalf("rating changed: %v", got.EloRatings)
		}
	})
}

func TestRepeatedWinsBetweenTwoAccountsAreWorthLess(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker, solver := addUser(t, s, "asker"), addUser(t, s, "solver")
		var deltas []int
		for range 3 {
			_, reward, err := s.AcceptAnswer(answer(t, s, ask(t, s, asker, 0), solver).ID, asker.ID)
			if err != nil {
				t.Fatal(err)
			}
			deltas = append(deltas, reward.EloDelta)
		}
		if !(deltas[0] > deltas[1] && deltas[1] > deltas[2]) {
			t.Fatalf("rewards should shrink: %v", deltas)
		}
	})
}

func TestVoting(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker, solver := addUser(t, s, "asker"), addUser(t, s, "solver")
		a := answer(t, s, ask(t, s, asker, 0), solver)

		steps := []struct {
			up   bool
			want models.VoteResult
		}{
			{true, models.VoteResult{Upvotes: 1, Vote: 1}},
			{false, models.VoteResult{Downvotes: 1, Vote: -1}}, // changed their mind
			{false, models.VoteResult{}},                       // withdrew
			{true, models.VoteResult{Upvotes: 1, Vote: 1}},
		}
		for i, step := range steps {
			if got := must[*models.VoteResult](t)(s.VoteAnswer(a.ID, asker.ID, step.up)); *got != step.want {
				t.Fatalf("step %d: got %+v, want %+v", i, *got, step.want)
			}
		}
		_, err := s.VoteAnswer(a.ID, solver.ID, true)
		wantKind(t, err, ErrForbidden)
		_, err = s.VoteAnswer("missing", asker.ID, true)
		wantKind(t, err, ErrNotFound)
	})
}

func TestListingAndPaging(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker := addUser(t, s, "asker")
		var last *models.Question
		for range 5 {
			last = ask(t, s, asker, 0)
			time.Sleep(2 * time.Millisecond) // distinct creation times
		}
		page := must[*models.QuestionPage](t)(s.ListQuestions(QuestionFilter{Language: "go", Status: "open", Page: 1, PerPage: 2}))
		if page.Total != 5 || page.TotalPages != 3 || len(page.Data) != 2 || page.Data[0].ID != last.ID || page.Data[0].Author.Username != "asker" {
			t.Fatalf("unexpected page: %+v", page)
		}
		for _, f := range []QuestionFilter{{Page: 9, PerPage: 2}, {Language: "rust", Page: 1, PerPage: 2}, {Status: "solved", Page: 1, PerPage: 2}} {
			if page := must[*models.QuestionPage](t)(s.ListQuestions(f)); page.Data == nil || len(page.Data) != 0 {
				t.Fatalf("%+v: want an empty, non-nil page, got %+v", f, page.Data)
			}
		}
	})
}

func TestMatchedExpertAndViewsAreSaved(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker, expert := addUser(t, s, "asker"), addUser(t, s, "expert")
		q := ask(t, s, asker, 0)
		if err := s.AssignExpert(q.ID, expert.ID, time.Now()); err != nil {
			t.Fatal(err)
		}
		if err := s.RecordView(q.ID); err != nil {
			t.Fatal(err)
		}
		got := must[*models.Question](t)(s.GetQuestion(q.ID))
		if got.MatchedExpert == nil || got.MatchedExpert.Username != "expert" || got.MatchedAt == nil || got.ViewCount != 1 {
			t.Fatalf("got %+v", got)
		}
		wantKind(t, s.AssignExpert("missing", expert.ID, time.Now()), ErrNotFound)
	})
}

func TestLeaderboardAndStats(t *testing.T) {
	eachStore(t, func(t *testing.T, s Store) {
		asker, solver := addUser(t, s, "asker"), addUser(t, s, "solver")
		if _, _, err := s.AcceptAnswer(answer(t, s, ask(t, s, asker, 0), solver).ID, asker.ID); err != nil {
			t.Fatal(err)
		}

		global := must[[]models.LeaderboardEntry](t)(s.GetLeaderboard("global", 10))
		if len(global) != 2 || global[0].User.Username != "solver" || global[0].Rank != 1 {
			t.Fatalf("unexpected ranking: %+v", global)
		}
		if global[0].User.Email != "" || global[0].User.Tokens != 0 {
			t.Fatal("the leaderboard must not expose private fields")
		}
		if byLang := must[[]models.LeaderboardEntry](t)(s.GetLeaderboard("go", 10)); len(byLang) != 1 || byLang[0].Elo != global[0].Elo {
			t.Fatalf("only rated users belong on a language ranking: %+v", byLang)
		}

		stats := must[*models.PlatformStats](t)(s.GetStats())
		if stats.TotalUsers != 2 || stats.TotalQuestions != 1 || stats.TotalSolved != 1 || stats.Languages["go"] != 1 {
			t.Fatalf("unexpected stats: %+v", stats)
		}
	})
}

func TestReturnedValuesAreCopies(t *testing.T) {
	s := newEmptyMemoryStore()
	u := addUser(t, s, "ada")
	u.Tokens = 1_000_000
	u.EloRatings["go"] = 3000
	if got := reload(t, s, u); got.Tokens != startingTokens || len(got.EloRatings) != 0 {
		t.Fatalf("stored user was changed from outside: %+v", got)
	}
}

func TestDemoDataIsConsistent(t *testing.T) {
	s := NewMemoryStore()
	for _, u := range s.users {
		history := must[[]models.EloChange](t)(s.GetEloHistory(u.ID))
		latest := map[string]int{}
		for _, h := range history {
			if _, seen := latest[h.Language]; !seen {
				latest[h.Language] = h.NewElo
			}
		}
		for lang, elo := range u.EloRatings {
			if latest[lang] != elo {
				t.Fatalf("%s: %s history ends at %d, rating is %d", u.Username, lang, latest[lang], elo)
			}
		}
	}
}
