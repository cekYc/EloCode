package queue

import (
	"testing"
	"time"

	"github.com/elocode/backend/internal/models"
)

type recorder struct {
	sent    map[string][]models.WSEventType
	offline map[string]bool
}

func (r *recorder) IsOnline(id string) bool { return !r.offline[id] }

func (r *recorder) Broadcast(e models.WSEvent) { r.SendToUser("*", e) }
func (r *recorder) SendToUser(id string, e models.WSEvent) {
	r.sent[id] = append(r.sent[id], e.Type)
}

func question(id string, bounty int) *models.Question {
	return &models.Question{ID: id, AuthorID: "asker", Language: "go", Difficulty: models.DiffMedium, MinElo: 1200, Bounty: bounty, CreatedAt: time.Now()}
}

func expert(id string, goElo int) Expert {
	return Expert{UserID: id, Username: id, Languages: []string{"go"}, Ratings: map[string]int{"go": goElo}, GlobalElo: 800}
}

func TestMatchesTheBestQualifiedExpert(t *testing.T) {
	events := &recorder{sent: map[string][]models.WSEventType{}}
	var saved []MatchResult
	r := NewRouter(events, nil, func(m MatchResult) { saved = append(saved, m) })

	r.JoinPool(expert("asker", 1700))  // may not solve their own question
	r.JoinPool(expert("novice", 900))  // below the minimum
	r.JoinPool(expert("legend", 2900)) // qualified, but far above the question
	r.JoinPool(expert("ideal", 1700))
	other := expert("rustacean", 1700)
	other.Languages = []string{"rust"}
	r.JoinPool(other)

	r.Enqueue(question("q1", 0))
	matches := r.ProcessQueue()
	if len(matches) != 1 || matches[0].ExpertID != "ideal" || len(saved) != 1 {
		t.Fatalf("got %+v", matches)
	}
	if len(events.sent["ideal"]) != 1 || len(events.sent["asker"]) != 1 || len(events.sent["*"]) != 1 {
		t.Fatalf("unexpected notifications: %+v", events.sent)
	}
	if r.MatchesToday() != 1 || len(r.ProcessQueue()) != 0 {
		t.Fatal("a question must be matched once")
	}
}

func TestExpertIsFreeAgainAfterTheQuestionIsSolved(t *testing.T) {
	r := NewRouter(nil, nil, nil)
	r.JoinPool(expert("e", 1700))
	r.Enqueue(question("q1", 0))
	r.Enqueue(question("q2", 50))

	if m := r.ProcessQueue(); len(m) != 1 || m[0].QuestionID != "q2" {
		t.Fatalf("one job at a time, highest bounty first: %+v", m)
	}
	r.JoinPool(expert("e", 1700)) // joining again must not free them
	if m := r.ProcessQueue(); len(m) != 0 {
		t.Fatalf("a busy expert got more work: %+v", m)
	}

	r.Complete("q2")
	if m := r.ProcessQueue(); len(m) != 1 || m[0].QuestionID != "q1" {
		t.Fatalf("expert should be free again: %+v", m)
	}
}

func TestQuestionsReturnToTheQueueWhenTheExpertLeaves(t *testing.T) {
	r := NewRouter(nil, nil, nil)
	r.JoinPool(expert("first", 1700))
	r.Enqueue(question("q1", 0))
	r.ProcessQueue()
	r.LeavePool("first")
	r.JoinPool(expert("second", 1700))
	if m := r.ProcessQueue(); len(m) != 1 || m[0].ExpertID != "second" {
		t.Fatalf("got %+v", m)
	}
}

func TestExpertsWhoClosedTheAppGetNoQuestions(t *testing.T) {
	events := &recorder{sent: map[string][]models.WSEventType{}, offline: map[string]bool{"e": true}}
	r := NewRouter(events, nil, nil)
	r.JoinPool(expert("e", 1700))
	r.Enqueue(question("q1", 0))

	if m := r.ProcessQueue(); len(m) != 0 || len(r.Experts()) != 1 {
		t.Fatalf("a short disconnect pauses matching but keeps the expert: %+v", m)
	}
	events.offline["e"] = false
	if m := r.ProcessQueue(); len(m) != 1 {
		t.Fatalf("back online, so the question should arrive: %+v", m)
	}

	events.offline["e"], r.grace = true, -time.Second // already over
	r.ProcessQueue()
	if len(r.Experts()) != 0 || r.Items()[0].Status != StatusPending {
		t.Fatal("after the grace period the expert leaves and the question waits again")
	}
}

func TestStats(t *testing.T) {
	r := NewRouter(nil, nil, nil)
	old := question("q1", 0)
	old.CreatedAt = time.Now().Add(-time.Minute)
	r.Restore([]*models.Question{old})
	if s := r.Stats(); s.TotalPending != 1 || s.TotalMatched != 0 || s.AvgWaitSeconds < 59 || s.AvgWaitSeconds > 62 {
		t.Fatalf("got %+v", s)
	}
}
