package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/elocode/backend/internal/auth"
	"github.com/elocode/backend/internal/database"
	"github.com/elocode/backend/internal/models"
	"github.com/elocode/backend/internal/queue"
	"github.com/elocode/backend/internal/sandbox"
	"github.com/elocode/backend/internal/ws"
)

// fakeAnonymizer masks the word "hunter2", or fails when it is down.
type fakeAnonymizer struct{ down bool }

func (f *fakeAnonymizer) Healthy() bool { return !f.down }

func (f *fakeAnonymizer) Anonymize(req AnonymizeRequest) (*AnonymizeResponse, error) {
	if f.down {
		return nil, errors.New("connection refused")
	}
	if req.Code == "too complex" {
		return nil, &ErrNotMaskable{Message: "try a smaller part"}
	}
	mask := func(text string) string {
		for _, name := range req.Config.HideNames {
			text = strings.ReplaceAll(text, name, "hidden")
		}
		return strings.ReplaceAll(text, "hunter2", "REDACTED")
	}
	texts := make([]string, len(req.Config.Texts))
	for i, text := range req.Config.Texts {
		texts[i] = mask(text)
	}
	return &AnonymizeResponse{
		AnonymizedCode:  mask(req.Code),
		SecretsRedacted: strings.Count(req.Code, "hunter2"),
		Texts:           texts,
	}, nil
}

type testAPI struct {
	t          *testing.T
	app        *fiber.App
	server     *Server
	anonymizer *fakeAnonymizer
}

func newTestAPI(t *testing.T) *testAPI {
	hub := ws.NewHub()
	anonymizer := &fakeAnonymizer{}
	server := &Server{
		Store:          database.NewMemoryStore(),
		StorageName:    "memory",
		Hub:            hub,
		Router:         queue.NewRouter(hub, nil, nil),
		Anonymizer:     anonymizer,
		Sandbox:        sandbox.NewRunner(false, time.Second),
		Tokens:         auth.NewTokens([]byte("test")),
		AllowedOrigins: "http://localhost:5173",
		RedisStatus:    func() string { return "disabled" },
	}
	return &testAPI{t: t, app: server.App(), server: server, anonymizer: anonymizer}
}

// call sends a request and returns the status and raw body.
func (a *testAPI) call(method, path, token string, body any) (int, string) {
	a.t.Helper()
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := a.app.Test(req, 5000)
	if err != nil {
		a.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// want sends a request, checks the status and decodes the body.
func want[T any](a *testAPI, status int, method, path, token string, body any) T {
	a.t.Helper()
	got, raw := a.call(method, path, token, body)
	if got != status {
		a.t.Fatalf("%s %s: status %d, want %d: %s", method, path, got, status, raw)
	}
	var out T
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		a.t.Fatalf("%s %s: %v: %s", method, path, err, raw)
	}
	return out
}

func (a *testAPI) signUp(name string) models.AuthResponse {
	a.t.Helper()
	return want[models.AuthResponse](a, 201, "POST", "/api/auth/register", "",
		models.RegisterReq{Username: name, Email: name + "@test.dev", Password: "secret1"})
}

func TestSignUpAndSignIn(t *testing.T) {
	a := newTestAPI(t)
	ada := a.signUp("ada")
	if ada.User.Email != "ada@test.dev" || ada.User.Tokens != 500 {
		t.Fatalf("you should see your own private fields: %+v", ada.User)
	}
	want[models.User](a, 200, "GET", "/api/me", ada.Token, nil)
	want[models.AuthResponse](a, 200, "POST", "/api/auth/login", "", models.LoginReq{Email: "ADA@test.dev", Password: "secret1"})

	for name, req := range map[string]models.RegisterReq{
		"short password": {Username: "bob", Email: "bob@test.dev", Password: "123"},
		"bad email":      {Username: "bob", Email: "bob", Password: "secret1"},
		"bad username":   {Username: "<b>", Email: "bob@test.dev", Password: "secret1"},
		"long password":  {Username: "bob", Email: "bob@test.dev", Password: strings.Repeat("x", 73)},
	} {
		if status, raw := a.call("POST", "/api/auth/register", "", req); status != 400 {
			t.Errorf("%s: status %d: %s", name, status, raw)
		}
	}
	if status, _ := a.call("POST", "/api/auth/register", "", models.RegisterReq{Username: "ADA", Email: "x@test.dev", Password: "secret1"}); status != 409 {
		t.Errorf("duplicate username: status %d", status)
	}
	if status, _ := a.call("POST", "/api/auth/login", "", models.LoginReq{Email: "ada@test.dev", Password: "wrong"}); status != 401 {
		t.Errorf("wrong password: status %d", status)
	}
	forged, _ := auth.NewTokens([]byte("elocode-jwt-secret-change-in-production")).Issue(ada.User.ID, "ada")
	if status, _ := a.call("GET", "/api/me", forged, nil); status != 401 {
		t.Errorf("a token signed with another secret was accepted")
	}
}

func TestOnlyTheAuthorSeesTheOriginalCode(t *testing.T) {
	a := newTestAPI(t)
	asker, other := a.signUp("asker"), a.signUp("other")
	q := want[models.Question](a, 201, "POST", "/api/questions", asker.Token, models.CreateQuestionReq{
		Title: "leak", Description: "I use hunter2", Code: `pw = "hunter2"`, Language: "py", Bounty: 100,
	})
	if q.Code != `pw = "hunter2"` || q.Language != "python" {
		t.Fatalf("author's view: %+v", q)
	}
	path := "/api/questions/" + q.ID
	for _, token := range []string{"", other.Token} {
		for _, url := range []string{path, "/api/questions?perPage=100"} {
			if _, raw := a.call("GET", url, token, nil); strings.Contains(raw, "hunter2") {
				t.Fatalf("%s leaks the secret: %s", url, raw)
			}
		}
	}
	if mine := want[models.Question](a, 200, "GET", path, asker.Token, nil); mine.ViewCount != 2 {
		t.Fatalf("author views must not count: %d", mine.ViewCount)
	}
}

func TestQuestionIsRefusedWhenItCannotBeMasked(t *testing.T) {
	a := newTestAPI(t)
	asker := a.signUp("asker")
	a.anonymizer.down = true
	req := models.CreateQuestionReq{Title: "t", Code: "x", Language: "go", Bounty: 100}
	if status, raw := a.call("POST", "/api/questions", asker.Token, req); status != 503 {
		t.Fatalf("status %d: %s", status, raw)
	}
	if me := want[models.User](a, 200, "GET", "/api/me", asker.Token, nil); me.Tokens != 500 {
		t.Fatalf("the bounty was taken anyway: %d tokens left", me.Tokens)
	}
}

func TestNameChoicesReachTheAnonymizer(t *testing.T) {
	a := newTestAPI(t)
	asker := a.signUp("asker")
	q := want[models.Question](a, 201, "POST", "/api/questions", asker.Token, models.CreateQuestionReq{
		Title: "Acme bug", Description: "in Acme", Code: "Acme()", Language: "go", HideNames: []string{"Acme"},
	})
	if q.Title != "hidden bug" || q.Description != "in hidden" || q.AnonymizedCode != "hidden()" {
		t.Fatalf("got %+v", q)
	}
}

func TestCodeThatCannotBeMaskedIsExplained(t *testing.T) {
	a := newTestAPI(t)
	asker := a.signUp("asker")
	for _, path := range []string{"/api/questions", "/api/anonymize"} {
		body := map[string]any{"title": "t", "code": "too complex", "language": "go"}
		if status, raw := a.call("POST", path, asker.Token, body); status != 422 || !strings.Contains(raw, "try a smaller part") {
			t.Errorf("%s: %d %s", path, status, raw)
		}
	}
}

func TestQuestionIsSolved(t *testing.T) {
	a := newTestAPI(t)
	asker, solver := a.signUp("asker"), a.signUp("solver")
	q := want[models.Question](a, 201, "POST", "/api/questions", asker.Token,
		models.CreateQuestionReq{Title: "t", Code: "x", Language: "go", Bounty: 100})
	answer := want[models.Answer](a, 201, "POST", "/api/questions/"+q.ID+"/answers", solver.Token, models.CreateAnswerReq{Code: "y"})

	vote := want[models.VoteResult](a, 200, "POST", "/api/answers/"+answer.ID+"/vote?type=up", asker.Token, nil)
	if vote.Upvotes != 1 || vote.Vote != 1 {
		t.Fatalf("unexpected vote: %+v", vote)
	}
	if status, _ := a.call("POST", "/api/answers/"+answer.ID+"/accept", solver.Token, nil); status != 403 {
		t.Fatalf("someone else accepted the answer: %d", status)
	}
	want[map[string]any](a, 200, "POST", "/api/answers/"+answer.ID+"/accept", asker.Token, nil)
	if me := want[models.User](a, 200, "GET", "/api/me", solver.Token, nil); me.Tokens != 600 || me.EloRatings["go"] <= 800 {
		t.Fatalf("solver was not rewarded: %+v", me)
	}
	for _, item := range a.server.Router.Items() {
		if item.QuestionID == q.ID {
			t.Fatal("a solved question must leave the queue")
		}
	}
	if status, _ := a.call("POST", "/api/questions/"+q.ID+"/answers", solver.Token, models.CreateAnswerReq{Code: "z"}); status != 409 {
		t.Fatalf("answering a solved question: status %d", status)
	}
}

func TestPrivateFieldsStayPrivate(t *testing.T) {
	a := newTestAPI(t)
	ada := a.signUp("ada")
	for _, path := range []string{"/api/leaderboard", "/api/questions", "/api/users/" + ada.User.ID} {
		if _, raw := a.call("GET", path, "", nil); strings.Contains(raw, "@") || strings.Contains(raw, "passwordHash") {
			t.Errorf("%s exposes private data: %s", path, raw)
		}
	}
}

func TestSignedOutVisitorsCannotChangeAnything(t *testing.T) {
	a := newTestAPI(t)
	for _, path := range []string{
		"/api/questions", "/api/questions/x/answers", "/api/answers/x/accept",
		"/api/answers/x/vote", "/api/queue/join", "/api/queue/leave", "/api/sandbox/execute",
	} {
		if status, _ := a.call("POST", path, "", map[string]string{"code": "print(1)", "language": "python"}); status != 401 {
			t.Errorf("POST %s: status %d, want 401", path, status)
		}
	}
}

func TestCodeOnlyRunsWhenTurnedOn(t *testing.T) {
	a := newTestAPI(t)
	ada := a.signUp("ada")
	program := map[string]string{"language": "python", "code": "print('hunter2')"}
	if status, raw := a.call("POST", "/api/sandbox/execute", ada.Token, program); status != 403 {
		t.Fatalf("status %d: %s", status, raw)
	}

	a.server.Sandbox = sandbox.NewRunner(true, 10*time.Second)
	status, raw := a.call("POST", "/api/sandbox/execute", ada.Token, program)
	if status == 422 {
		t.Skip("python is not installed")
	}
	if status != 200 || strings.Contains(raw, "hunter2") || !strings.Contains(raw, `"secretsRedacted":1`) {
		t.Fatalf("status %d: %s", status, raw)
	}
	a.anonymizer.down = true
	if status, raw := a.call("POST", "/api/sandbox/execute", ada.Token, program); status != 503 || strings.Contains(raw, "hunter2") {
		t.Fatalf("unchecked output was shown: %d %s", status, raw)
	}
}

func TestOtherSitesAreNotAllowed(t *testing.T) {
	a := newTestAPI(t)
	for origin, allowed := range map[string]bool{"http://localhost:5173": true, "https://evil.example": false} {
		req := httptest.NewRequest("GET", "/api/stats", nil)
		req.Header.Set("Origin", origin)
		resp, err := a.app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin") == origin; got != allowed {
			t.Errorf("%s allowed: %v, want %v", origin, got, allowed)
		}
	}
}

func TestErrorsDoNotRevealInternals(t *testing.T) {
	a := newTestAPI(t)
	if status, raw := a.call("GET", "/api/questions/missing", "", nil); status != 404 || raw != `{"error":"question not found"}` {
		t.Errorf("%d %s", status, raw)
	}
	if status, raw := a.call("GET", "/nope", "", nil); status != 404 || !strings.Contains(raw, "error") {
		t.Errorf("%d %s", status, raw)
	}
}

func TestDifficultyGrowsWithTheCode(t *testing.T) {
	if got := inferDifficulty("x = 1", "python", nil); got != models.DiffEasy {
		t.Errorf("one line is %s", got)
	}
	if got := inferDifficulty(strings.Repeat("x = 1\n", 300), "python", nil); got != models.DiffExpert {
		t.Errorf("300 lines are %s", got)
	}
}

func TestPasswordGuessingIsSlowedDown(t *testing.T) {
	a := newTestAPI(t)
	guess := map[string]string{"email": "go@demo.com", "password": "wrong-password"}
	for range 10 {
		if status, body := a.call("POST", "/api/auth/login", "", guess); status != fiber.StatusUnauthorized {
			t.Fatalf("status %d: %s", status, body)
		}
	}
	if status, body := a.call("POST", "/api/auth/login", "", guess); status != fiber.StatusTooManyRequests || !strings.Contains(body, "wait a minute") {
		t.Errorf("status %d: %s", status, body)
	}
	// Each route has its own limit.
	if status, _ := a.call("POST", "/api/anonymize", "", map[string]string{"code": "x", "language": "go"}); status != fiber.StatusOK {
		t.Errorf("masking is blocked too: status %d", status)
	}
}

func TestVisitorsBehindAProxyAreToldApart(t *testing.T) {
	attempt := func(app *fiber.App, visitor string) int {
		req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"email":"go@demo.com","password":"wrong-password"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Real-IP", visitor)
		resp, err := app.Test(req, 5000)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode
	}
	for proxies, expected := range map[string]int{
		"0.0.0.0": fiber.StatusUnauthorized,    // the address that app.Test uses
		"":        fiber.StatusTooManyRequests, // anyone could send the header
	} {
		a := newTestAPI(t)
		a.server.TrustedProxies = proxies
		app := a.server.App()
		for range 10 {
			attempt(app, "203.0.113.1")
		}
		if status := attempt(app, "203.0.113.2"); status != expected {
			t.Errorf("proxies %q: status %d, expected %d", proxies, status, expected)
		}
	}
}
