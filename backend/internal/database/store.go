package database

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/elocode/backend/internal/matchmaker"
	"github.com/elocode/backend/internal/models"
	"github.com/google/uuid"
)

// startingTokens is the bounty balance granted to every new account.
const startingTokens = 500

// In-memory store for MVP — will be replaced with PostgreSQL
type Store struct {
	mu         sync.RWMutex
	users      map[string]*models.User
	questions  map[string]*models.Question
	answers    map[string]*models.Answer
	eloHistory []models.EloChange
}

func NewStore() *Store {
	s := &Store{
		users:     make(map[string]*models.User),
		questions: make(map[string]*models.Question),
		answers:   make(map[string]*models.Answer),
	}
	s.seedData()
	return s
}

// --- User Operations ---

func (s *Store) CreateUser(username, email, passwordHash string) (*models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check uniqueness
	for _, u := range s.users {
		if u.Email == email {
			return nil, fmt.Errorf("email already registered")
		}
		if u.Username == username {
			return nil, fmt.Errorf("username already taken")
		}
	}

	user := &models.User{
		ID:           uuid.New().String(),
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		AvatarURL:    fmt.Sprintf("https://api.dicebear.com/9.x/identicon/svg?seed=%s", username),
		EloRatings:   make(map[string]int),
		GlobalElo:    matchmaker.DefaultElo,
		Tokens:       startingTokens,
		Stats:        models.UserStats{},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	setUserRank(user)

	s.users[user.ID] = user
	return user, nil
}

// setUserRank refreshes a user's tier, division, and label from their global Elo.
func setUserRank(u *models.User) {
	tier, div := models.RankFor(u.GlobalElo)
	u.Rank = tier
	u.Division = div
	u.RankLabel = models.RankLabel(u.GlobalElo)
}

func (s *Store) GetUserByID(id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	return u, nil
}

func (s *Store) GetUserByEmail(email string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

func (s *Store) GetAllUsers() []*models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	users := make([]*models.User, 0, len(s.users))
	for _, u := range s.users {
		users = append(users, u)
	}
	return users
}

func (s *Store) UpdateUserElo(userID, language string, newElo int, delta int, reason, relatedID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.updateUserEloLocked(userID, language, newElo, delta, reason, relatedID)
}

// updateUserEloLocked applies an Elo change and records history.
// The caller must already hold s.mu.
func (s *Store) updateUserEloLocked(userID, language string, newElo int, delta int, reason, relatedID string) error {
	u, ok := s.users[userID]
	if !ok {
		return fmt.Errorf("user not found")
	}

	oldElo := u.EloRatings[language]
	u.EloRatings[language] = newElo

	// Recalculate global elo (average of all language elos)
	total := 0
	count := 0
	for _, elo := range u.EloRatings {
		total += elo
		count++
	}
	if count > 0 {
		u.GlobalElo = total / count
	}
	setUserRank(u)
	u.UpdatedAt = time.Now()

	s.eloHistory = append(s.eloHistory, models.EloChange{
		ID:        uuid.New().String(),
		UserID:    userID,
		Language:  language,
		OldElo:    oldElo,
		NewElo:    newElo,
		Delta:     delta,
		Reason:    reason,
		RelatedID: relatedID,
		CreatedAt: time.Now(),
	})

	return nil
}

// --- Question Operations ---

func (s *Store) CreateQuestion(q *models.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Escrow the bounty from the author's balance up front; it's released to
	// the solver when an answer is accepted.
	if q.Bounty > 0 {
		author, ok := s.users[q.AuthorID]
		if !ok {
			return fmt.Errorf("author not found")
		}
		if author.Tokens < q.Bounty {
			return fmt.Errorf("insufficient balance: bounty of %d exceeds your %d tokens", q.Bounty, author.Tokens)
		}
		author.Tokens -= q.Bounty
	}

	q.ID = uuid.New().String()
	q.CreatedAt = time.Now()
	q.UpdatedAt = time.Now()
	q.Status = models.StatusOpen
	q.ViewCount = 0
	q.AnswerCount = 0

	// Calculate minElo based on difficulty
	switch q.Difficulty {
	case models.DiffEasy:
		q.MinElo = 0
	case models.DiffMedium:
		q.MinElo = 1200
	case models.DiffHard:
		q.MinElo = 1600
	case models.DiffExpert:
		q.MinElo = 2000
	}

	s.questions[q.ID] = q

	// Update author stats
	if u, ok := s.users[q.AuthorID]; ok {
		u.Stats.QuestionsAsked++
	}

	return nil
}

func (s *Store) GetQuestionByID(id string) (*models.Question, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	q, ok := s.questions[id]
	if !ok {
		return nil, fmt.Errorf("question not found")
	}
	q.ViewCount++

	// Attach author
	if u, ok := s.users[q.AuthorID]; ok {
		q.Author = u
	}

	// Attach answers
	q.Answers = make([]models.Answer, 0)
	for _, a := range s.answers {
		if a.QuestionID == id {
			ans := *a
			if u, ok := s.users[a.AuthorID]; ok {
				ans.Author = u
			}
			q.Answers = append(q.Answers, ans)
		}
	}
	sort.Slice(q.Answers, func(i, j int) bool {
		if q.Answers[i].IsAccepted != q.Answers[j].IsAccepted {
			return q.Answers[i].IsAccepted
		}
		return q.Answers[i].Upvotes-q.Answers[i].Downvotes > q.Answers[j].Upvotes-q.Answers[j].Downvotes
	})

	return q, nil
}

func (s *Store) GetQuestions(language, status string, page, perPage int) (*models.PaginatedResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var filtered []*models.Question
	for _, q := range s.questions {
		if language != "" && !strings.EqualFold(q.Language, language) {
			continue
		}
		if status != "" && string(q.Status) != status {
			continue
		}
		qCopy := *q
		if u, ok := s.users[q.AuthorID]; ok {
			qCopy.Author = u
		}
		// Count answers
		count := 0
		for _, a := range s.answers {
			if a.QuestionID == q.ID {
				count++
			}
		}
		qCopy.AnswerCount = count
		filtered = append(filtered, &qCopy)
	}

	// Sort by newest
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})

	total := len(filtered)
	totalPages := int(math.Ceil(float64(total) / float64(perPage)))
	start := (page - 1) * perPage
	end := start + perPage
	if start >= total {
		filtered = []*models.Question{}
	} else {
		if end > total {
			end = total
		}
		filtered = filtered[start:end]
	}

	return &models.PaginatedResponse{
		Data:       filtered,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// --- Answer Operations ---

func (s *Store) CreateAnswer(a *models.Answer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a.ID = uuid.New().String()
	a.CreatedAt = time.Now()
	s.answers[a.ID] = a

	if q, ok := s.questions[a.QuestionID]; ok {
		q.AnswerCount++
		q.UpdatedAt = time.Now()
	}
	return nil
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

// AcceptAnswer marks an answer accepted, solves the question, and rewards the
// solver with Elo (by language + difficulty), the bounty, and a solved stat.
// Returns the applied rewards, or a nil outcome when nothing was awarded
// (e.g. the author accepted their own answer).
func (s *Store) AcceptAnswer(answerID, userID string) (*AcceptOutcome, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	answer, ok := s.answers[answerID]
	if !ok {
		return nil, fmt.Errorf("answer not found")
	}

	q, ok := s.questions[answer.QuestionID]
	if !ok {
		return nil, fmt.Errorf("question not found")
	}

	if q.AuthorID != userID {
		return nil, fmt.Errorf("only question author can accept answers")
	}
	if q.Status == models.StatusSolved {
		return nil, fmt.Errorf("question already solved")
	}

	// Unaccept previous answers on this question
	for _, a := range s.answers {
		if a.QuestionID == answer.QuestionID {
			a.IsAccepted = false
		}
	}

	answer.IsAccepted = true
	q.Status = models.StatusSolved
	q.UpdatedAt = time.Now()

	// Reward the solver. Self-accepts (author answering their own question)
	// earn nothing.
	solver, ok := s.users[answer.AuthorID]
	if !ok || solver.ID == q.AuthorID {
		return nil, nil
	}

	diffElo := matchmaker.DifficultyToElo(string(q.Difficulty))
	if _, rated := solver.EloRatings[q.Language]; !rated {
		// Seed the baseline so the first solve in a language records a
		// consistent oldElo in the history (not 0).
		solver.EloRatings[q.Language] = matchmaker.DefaultElo
	}
	oldElo := solver.EloRatings[q.Language]
	baseDelta := matchmaker.CalculateEloChange(oldElo, diffElo, 1.0, solver.Stats.QuestionsSolved)

	// Anti-farm: scale the Elo award down (bounty is unaffected).
	pairFactor := s.pairDiminishingFactor(q.AuthorID, answer.AuthorID, answer.ID)
	engagementFactor := s.engagementFactor(q, answer)
	delta := int(math.Round(float64(baseDelta) * pairFactor * engagementFactor))
	newElo := oldElo + delta

	_ = s.updateUserEloLocked(answer.AuthorID, q.Language, newElo, delta, "answer_accepted", q.ID)

	solver.Stats.QuestionsSolved++
	solver.Stats.BountyEarned += q.Bounty
	solver.Tokens += q.Bounty // release the escrowed bounty to the solver

	return &AcceptOutcome{
		SolverID:      solver.ID,
		Language:      q.Language,
		OldElo:        oldElo,
		NewElo:        newElo,
		EloDelta:      delta,
		BountyAwarded: q.Bounty,
		QuestionID:    q.ID,
		AnswerID:      answerID,
	}, nil
}

// pairDiminishingFactor returns a multiplier (≤1) that shrinks the Elo reward
// when the same asker→solver pair repeatedly trades accepted answers — the
// signature of two-account collusion. Caller must hold s.mu.
func (s *Store) pairDiminishingFactor(askerID, solverID, currentAnswerID string) float64 {
	prior := 0
	for _, a := range s.answers {
		if a.ID == currentAnswerID || !a.IsAccepted || a.AuthorID != solverID {
			continue
		}
		if qa, ok := s.questions[a.QuestionID]; ok && qa.AuthorID == askerID {
			prior++
		}
	}
	return 1.0 / float64(1+prior) // 1, 1/2, 1/3, …
}

// engagementFactor returns 1.0 when a question shows genuine third-party
// interest, otherwise 0.5 — discouraging silent self-dealing. Caller must hold s.mu.
func (s *Store) engagementFactor(q *models.Question, accepted *models.Answer) float64 {
	answerers := make(map[string]bool)
	for _, a := range s.answers {
		if a.QuestionID == q.ID {
			answerers[a.AuthorID] = true
		}
	}
	netVotes := accepted.Upvotes - accepted.Downvotes
	if len(answerers) >= 2 || netVotes >= 1 || q.ViewCount >= 15 {
		return 1.0
	}
	return 0.5
}

func (s *Store) VoteAnswer(answerID string, upvote bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.answers[answerID]
	if !ok {
		return fmt.Errorf("answer not found")
	}
	if upvote {
		a.Upvotes++
	} else {
		a.Downvotes++
	}
	return nil
}

// --- Leaderboard ---

func (s *Store) GetLeaderboard(language string, limit int) []models.LeaderboardEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	type entry struct {
		user *models.User
		elo  int
	}

	var entries []entry
	for _, u := range s.users {
		if language == "" || language == "global" {
			entries = append(entries, entry{user: u, elo: u.GlobalElo})
		} else {
			if elo, ok := u.EloRatings[language]; ok {
				entries = append(entries, entry{user: u, elo: elo})
			}
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].elo > entries[j].elo
	})

	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}

	result := make([]models.LeaderboardEntry, len(entries))
	for i, e := range entries {
		tier, div := models.RankFor(e.elo)
		result[i] = models.LeaderboardEntry{
			Rank:     i + 1,
			User:     e.user,
			Elo:      e.elo,
			Language: language,
			Tier:     tier,
			Division: div,
			Label:    models.RankLabel(e.elo),
		}
	}
	return result
}

func (s *Store) GetEloHistory(userID string) []models.EloChange {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var history []models.EloChange
	for _, h := range s.eloHistory {
		if h.UserID == userID {
			history = append(history, h)
		}
	}
	return history
}

// --- Seed Data for MVP Demo ---
func (s *Store) seedData() {
	// Create demo users with varying Elo
	users := []struct {
		username string
		email    string
		elos     map[string]int
		stats    models.UserStats
		bio      string
	}{
		{
			username: "rustacean_42",
			email:    "rust@demo.com",
			elos:     map[string]int{"rust": 2450, "go": 1900, "c++": 2100},
			stats:    models.UserStats{QuestionsSolved: 342, QuestionsAsked: 12, AcceptRate: 96.5, AvgResponseTime: 180, Streak: 45, BountyEarned: 15200},
			bio:      "Systems engineer. Rust evangelist. Zero-cost abstractions enthusiast.",
		},
		{
			username: "go_ninja",
			email:    "go@demo.com",
			elos:     map[string]int{"go": 2280, "rust": 1650, "python": 1800},
			stats:    models.UserStats{QuestionsSolved: 289, QuestionsAsked: 28, AcceptRate: 94.2, AvgResponseTime: 240, Streak: 32, BountyEarned: 11800},
			bio:      "Concurrency is not parallelism. Go proverbs are life.",
		},
		{
			username: "ptr_wizard",
			email:    "cpp@demo.com",
			elos:     map[string]int{"c++": 2650, "rust": 2100, "c": 2300},
			stats:    models.UserStats{QuestionsSolved: 512, QuestionsAsked: 5, AcceptRate: 98.1, AvgResponseTime: 120, Streak: 78, BountyEarned: 28500},
			bio:      "C++ Standards Committee contributor. Template metaprogramming wizard.",
		},
		{
			username: "async_master",
			email:    "ts@demo.com",
			elos:     map[string]int{"typescript": 2050, "javascript": 1950, "python": 1700},
			stats:    models.UserStats{QuestionsSolved: 198, QuestionsAsked: 45, AcceptRate: 91.0, AvgResponseTime: 300, Streak: 18, BountyEarned: 6200},
			bio:      "Full-stack dev. TypeScript absolutist. Async/await everything.",
		},
		{
			username: "kernel_hacker",
			email:    "kernel@demo.com",
			elos:     map[string]int{"c": 2800, "c++": 2400, "rust": 1900},
			stats:    models.UserStats{QuestionsSolved: 678, QuestionsAsked: 3, AcceptRate: 99.2, AvgResponseTime: 90, Streak: 120, BountyEarned: 42000},
			bio:      "Linux kernel contributor. If it compiles, it ships.",
		},
		{
			username: "py_alchemist",
			email:    "py@demo.com",
			elos:     map[string]int{"python": 2200, "rust": 1400, "go": 1500},
			stats:    models.UserStats{QuestionsSolved: 245, QuestionsAsked: 67, AcceptRate: 88.5, AvgResponseTime: 420, Streak: 14, BountyEarned: 8900},
			bio:      "ML engineer by day, CPython contributor by night.",
		},
		{
			username: "jvm_sensei",
			email:    "java@demo.com",
			elos:     map[string]int{"java": 2350, "kotlin": 2100, "scala": 1800},
			stats:    models.UserStats{QuestionsSolved: 315, QuestionsAsked: 22, AcceptRate: 93.7, AvgResponseTime: 200, Streak: 55, BountyEarned: 16700},
			bio:      "JVM internals expert. GC tuning is an art form.",
		},
		{
			username: "low_level_lucy",
			email:    "asm@demo.com",
			elos:     map[string]int{"c": 2500, "assembly": 2700, "rust": 1750},
			stats:    models.UserStats{QuestionsSolved: 421, QuestionsAsked: 8, AcceptRate: 97.3, AvgResponseTime: 150, Streak: 89, BountyEarned: 31200},
			bio:      "Embedded systems. RISC-V enthusiast. Assembly is poetry.",
		},
	}

	for _, u := range users {
		user := &models.User{
			ID:           uuid.New().String(),
			Username:     u.username,
			Email:        u.email,
			PasswordHash: "$2a$10$demo_hash_placeholder",
			AvatarURL:    fmt.Sprintf("https://api.dicebear.com/9.x/identicon/svg?seed=%s", u.username),
			Bio:          u.bio,
			EloRatings:   u.elos,
			Tokens:       5000,
			Stats:        u.stats,
			CreatedAt:    time.Now().Add(-time.Duration(len(u.username)) * 24 * time.Hour),
			UpdatedAt:    time.Now(),
		}

		// Calculate global elo
		total := 0
		count := 0
		for _, elo := range u.elos {
			total += elo
			count++
		}
		user.GlobalElo = total / count
		setUserRank(user)

		s.users[user.ID] = user
	}

	// Get user IDs for questions
	var userIDs []string
	for id := range s.users {
		userIDs = append(userIDs, id)
	}

	// Seed questions
	questions := []struct {
		title      string
		desc       string
		code       string
		lang       string
		tags       []string
		difficulty models.DifficultyLevel
		bounty     int
		authorIdx  int
	}{
		{
			title:      "Rust: Lifetime mismatch in async trait implementation",
			desc:       "I'm implementing an async trait with a method that returns a reference, but the compiler is complaining about lifetime bounds. The trait uses `async_trait` macro but the lifetime of the returned reference doesn't satisfy the trait bound.",
			code:       "use async_trait::async_trait;\nuse std::sync::Arc;\n\n#[async_trait]\npub trait DataStore {\n    async fn get(&self, key: &str) -> Option<&[u8]>;\n}\n\nstruct MemStore {\n    data: Arc<dashmap::DashMap<String, Vec<u8>>>,\n}\n\n#[async_trait]\nimpl DataStore for MemStore {\n    async fn get(&self, key: &str) -> Option<&[u8]> {\n        self.data.get(key).map(|v| v.value().as_slice())\n    }\n}",
			lang:       "rust",
			tags:       []string{"lifetime", "async", "trait", "borrow-checker"},
			difficulty: models.DiffExpert,
			bounty:     500,
			authorIdx:  3,
		},
		{
			title:      "Go: Goroutine leak in fan-out/fan-in pattern",
			desc:       "My worker pool goroutines are not being cleaned up properly when the context is cancelled. The program's memory keeps growing in production. I suspect the issue is in how I'm handling the done channel.",
			code:       "func fanOut(ctx context.Context, input <-chan Work, workers int) <-chan Result {\n    results := make(chan Result)\n    var wg sync.WaitGroup\n    \n    for i := 0; i < workers; i++ {\n        wg.Add(1)\n        go func() {\n            defer wg.Done()\n            for work := range input {\n                result := process(work)\n                results <- result  // blocks if nobody reads\n            }\n        }()\n    }\n    \n    go func() {\n        wg.Wait()\n        close(results)\n    }()\n    \n    return results\n}",
			lang:       "go",
			tags:       []string{"goroutine", "concurrency", "memory-leak", "context"},
			difficulty: models.DiffHard,
			bounty:     300,
			authorIdx:  5,
		},
		{
			title:      "C++: SEGFAULT in custom allocator with placement new",
			desc:       "Getting a segmentation fault when using placement new with my custom pool allocator. The crash happens on the second allocation cycle after the pool is reset. Valgrind shows invalid read in the destructor call.",
			code:       "template<typename T, size_t PoolSize = 1024>\nclass PoolAllocator {\n    alignas(T) char pool_[PoolSize * sizeof(T)];\n    size_t offset_ = 0;\n    \npublic:\n    T* allocate() {\n        if (offset_ >= PoolSize) return nullptr;\n        void* ptr = pool_ + (offset_ * sizeof(T));\n        offset_++;\n        return static_cast<T*>(ptr);\n    }\n    \n    void deallocate(T* ptr) {\n        ptr->~T();  // Crash here on 2nd cycle\n    }\n    \n    void reset() {\n        offset_ = 0;  // Bug: doesn't call destructors\n    }\n};",
			lang:       "c++",
			tags:       []string{"memory", "allocator", "placement-new", "segfault"},
			difficulty: models.DiffExpert,
			bounty:     750,
			authorIdx:  0,
		},
		{
			title:      "Python: asyncio.gather swallowing exceptions silently",
			desc:       "Using asyncio.gather with return_exceptions=False but some coroutine failures are being silently ignored. The error handler never fires for certain timeout scenarios.",
			code:       "async def fetch_all(urls: list[str]) -> list[dict]:\n    async with aiohttp.ClientSession() as session:\n        tasks = [fetch_one(session, url) for url in urls]\n        try:\n            results = await asyncio.gather(*tasks)\n            return results\n        except Exception as e:\n            logger.error(f\"Gather failed: {e}\")\n            # Only catches the FIRST exception\n            # Other tasks may still be running!\n            return []\n\nasync def fetch_one(session, url):\n    async with session.get(url, timeout=5) as resp:\n        return await resp.json()",
			lang:       "python",
			tags:       []string{"asyncio", "concurrency", "error-handling"},
			difficulty: models.DiffMedium,
			bounty:     150,
			authorIdx:  6,
		},
		{
			title:      "TypeScript: Conditional type inference breaks with mapped types",
			desc:       "Trying to create a type-safe event emitter where the listener callback parameter types are inferred from an event map. The conditional type works for simple cases but breaks when combined with mapped types.",
			code:       "type EventMap = {\n  'user:login': { userId: string; timestamp: number };\n  'user:logout': { userId: string };\n  'data:sync': { records: unknown[]; source: string };\n};\n\ntype EventHandler<T extends keyof EventMap> = (payload: EventMap[T]) => void;\n\nclass TypedEmitter {\n  private handlers = new Map<string, Function[]>();\n\n  on<K extends keyof EventMap>(event: K, handler: EventHandler<K>): void {\n    // Works fine\n  }\n\n  emit<K extends keyof EventMap>(event: K, payload: EventMap[K]): void {\n    // Type error when iterating handlers\n    this.handlers.get(event)?.forEach(h => h(payload));\n  }\n}",
			lang:       "typescript",
			tags:       []string{"type-system", "generics", "conditional-types"},
			difficulty: models.DiffHard,
			bounty:     250,
			authorIdx:  3,
		},
		{
			title:      "Go: Race condition in concurrent map with RWMutex",
			desc:       "Despite using sync.RWMutex, I'm still getting data races detected by -race flag. The issue seems to be with the iteration over the map while other goroutines are writing.",
			code:       "type Cache struct {\n    mu    sync.RWMutex\n    items map[string]*Item\n}\n\nfunc (c *Cache) Get(key string) (*Item, bool) {\n    c.mu.RLock()\n    defer c.mu.RUnlock()\n    item, ok := c.items[key]\n    return item, ok  // Bug: returning pointer under RLock\n}\n\nfunc (c *Cache) Set(key string, item *Item) {\n    c.mu.Lock()\n    defer c.mu.Unlock()\n    c.items[key] = item\n}\n\nfunc (c *Cache) Cleanup() {\n    c.mu.Lock()\n    defer c.mu.Unlock()\n    for k, v := range c.items {\n        if v.IsExpired() {\n            delete(c.items, k)\n        }\n    }\n}",
			lang:       "go",
			tags:       []string{"race-condition", "mutex", "concurrency", "map"},
			difficulty: models.DiffMedium,
			bounty:     200,
			authorIdx:  1,
		},
	}

	for _, qData := range questions {
		authorID := userIDs[qData.authorIdx%len(userIDs)]
		q := &models.Question{
			ID:          uuid.New().String(),
			AuthorID:    authorID,
			Title:       qData.title,
			Description: qData.desc,
			Code:        qData.code,
			// Seed content is intentionally public demo code (no secrets); expose
			// it as the "anonymized" version so non-authors can view it.
			AnonymizedCode: qData.code,
			Language:       qData.lang,
			Tags:           qData.tags,
			Difficulty:     qData.difficulty,
			Bounty:         qData.bounty,
			Status:         models.StatusOpen,
			ViewCount:      int(time.Now().UnixNano() % 500),
			CreatedAt:      time.Now().Add(-time.Duration(len(qData.title)%48) * time.Hour),
			UpdatedAt:      time.Now(),
		}
		switch q.Difficulty {
		case models.DiffEasy:
			q.MinElo = 0
		case models.DiffMedium:
			q.MinElo = 1200
		case models.DiffHard:
			q.MinElo = 1600
		case models.DiffExpert:
			q.MinElo = 2000
		}
		s.questions[q.ID] = q
	}

	// Seed some elo history for demo charts
	for _, uid := range userIDs {
		u := s.users[uid]
		for lang, elo := range u.EloRatings {
			for i := 30; i >= 0; i-- {
				delta := (int(time.Now().UnixNano()) % 60) - 25
				oldElo := elo - delta*(i+1)/5
				s.eloHistory = append(s.eloHistory, models.EloChange{
					ID:        uuid.New().String(),
					UserID:    uid,
					Language:  lang,
					OldElo:    oldElo,
					NewElo:    oldElo + delta,
					Delta:     delta,
					Reason:    "answer_accepted",
					CreatedAt: time.Now().Add(-time.Duration(i) * 24 * time.Hour),
				})
			}
		}
	}
}

// MarshalJSON helper for clean API responses
func (s *Store) UserToJSON(u *models.User) ([]byte, error) {
	return json.Marshal(u)
}
