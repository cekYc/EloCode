package database

import (
	"fmt"
	"time"

	"github.com/elocode/backend/internal/models"
	"github.com/google/uuid"
)

// seedDemoData fills an empty memory store so the app has something to show
// during development. Demo accounts have no usable password.
func (s *MemoryStore) seedDemoData() {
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

	now := time.Now()
	userIDs := make([]string, 0, len(users))
	for i, u := range users {
		user := newUser(u.username, u.email, "")
		user.Bio = u.bio
		user.Tokens = 5000
		user.Stats = u.stats
		user.CreatedAt = now.AddDate(0, -i-3, 0)
		for lang, elo := range u.elos {
			setElo(user, lang, elo)
			s.seedEloHistory(user.ID, lang, elo, now)
		}
		s.users[user.ID] = user
		userIDs = append(userIDs, user.ID)
	}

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

	for i, data := range questions {
		created := now.Add(-time.Duration(i*7+2) * time.Hour)
		q := &models.Question{
			ID:             uuid.NewString(),
			AuthorID:       userIDs[data.authorIdx],
			Title:          data.title,
			Description:    data.desc,
			Code:           data.code,
			AnonymizedCode: data.code,
			Language:       data.lang,
			Tags:           data.tags,
			Difficulty:     data.difficulty,
			MinElo:         minEloFor(data.difficulty),
			Bounty:         data.bounty,
			Status:         models.StatusOpen,
			ViewCount:      40 + i*23,
			CreatedAt:      created,
			UpdatedAt:      created,
		}
		s.questions[q.ID] = q
	}
}

// seedEloHistory invents a month of steady climbing that ends at the current rating.
func (s *MemoryStore) seedEloHistory(userID, language string, elo int, now time.Time) {
	deltas := []int{14, -6, 11, 9, -4, 17, 8, 12}
	for i, delta := range deltas {
		s.eloHistory = append(s.eloHistory, models.EloChange{
			ID:        fmt.Sprintf("seed-%s-%s-%d", userID, language, i),
			UserID:    userID,
			Language:  language,
			OldElo:    elo - delta,
			NewElo:    elo,
			Delta:     delta,
			Reason:    "answer_accepted",
			CreatedAt: now.AddDate(0, 0, -4*i-1),
		})
		elo -= delta
	}
}
