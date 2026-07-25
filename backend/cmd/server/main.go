package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/contrib/websocket"

	"github.com/elocode/backend/internal/api"
	"github.com/elocode/backend/internal/database"
	"github.com/elocode/backend/internal/queue"
	"github.com/elocode/backend/internal/ws"
)

func main() {
	// Initialize store, WebSocket hub, and matchmaking router
	store := database.NewStore(os.Getenv("DATABASE_URL"))
	hub := ws.NewHub()
	go hub.Run()

	// Initialize Redis Streams (optional — graceful fallback to in-memory)
	var redisClient *queue.RedisStreamClient
	if redisURL := os.Getenv("REDIS_URL"); redisURL != "" {
		var err error
		redisClient, err = queue.NewRedisStreamClient(redisURL)
		if err != nil {
			log.Printf("⚠️  Redis connection failed: %v (continuing without Redis)", err)
			redisClient = nil
		}
	} else {
		log.Println("ℹ️  REDIS_URL not set — running in in-memory only mode")
	}

	router := queue.NewRouter(hub, redisClient)
	go router.AutoMatch()

	handler := api.NewHandler(store, hub, router)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "EloCode API",
		ServerHeader: "EloCode",
		BodyLimit:    10 * 1024 * 1024, // 10MB
		// Return immutable copies from c.Params/c.Query/etc. Without this,
		// strings like a question ID read via c.Params and stored (e.g. on an
		// Answer) point into Fiber's reused buffer and get corrupted by later
		// requests.
		Immutable: true,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "${time} | ${status} | ${latency} | ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, PATCH, OPTIONS",
	}))

	// --- Routes ---

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		redisStatus := "disabled"
		if redisClient != nil && redisClient.Ping() {
			redisStatus = "connected"
		} else if redisClient != nil {
			redisStatus = "disconnected"
		}

		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "elocode-api",
			"version": "0.2.0",
			"redis":   redisStatus,
			"online":  hub.GetOnlineCount(),
		})
	})

	// Auth
	app.Post("/api/auth/register", handler.Register)
	app.Post("/api/auth/login", handler.Login)

	// Public
	app.Get("/api/stats", handler.GetStats)
	app.Get("/api/leaderboard", handler.GetLeaderboard)
	app.Get("/api/questions", handler.OptionalAuth(), handler.GetQuestions)
	app.Get("/api/questions/:id", handler.OptionalAuth(), handler.GetQuestion)
	app.Get("/api/users/:id", handler.GetProfile)
	app.Get("/api/users/:id/elo-history", handler.GetEloHistory)
	app.Get("/api/matchmaker/info", handler.GetMatchInfo)

	// Anonymizer (proxied to Rust microservice)
	app.Post("/api/anonymize", handler.AnonymizeCode)
	app.Get("/api/anonymizer/health", handler.AnonymizerHealth)
	app.Post("/api/sandbox/execute", handler.ExecuteSandbox)

	// Queue (public)
	app.Get("/api/queue/status", handler.GetQueueStatus)
	app.Get("/api/queue/experts", handler.GetExpertPool)
	app.Get("/api/queue/history", handler.GetMatchHistory)


	// Protected
	protected := app.Group("/api", handler.AuthMiddleware())
	protected.Get("/me", handler.GetMe)
	protected.Post("/questions", handler.CreateQuestion)
	protected.Post("/questions/:id/answers", handler.CreateAnswer)
	protected.Post("/answers/:answerId/accept", handler.AcceptAnswer)
	protected.Post("/answers/:answerId/vote", handler.VoteAnswer)
	protected.Post("/queue/join", handler.JoinExpertPool)
	protected.Post("/queue/leave", handler.LeaveExpertPool)

	// WebSocket
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws", websocket.New(handler.HandleWebSocket))

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 EloCode API starting on :%s", port)
	log.Fatal(app.Listen(":" + port))
}
