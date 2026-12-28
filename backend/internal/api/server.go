// Package api exposes EloCode over HTTP and WebSocket.
package api

import (
	"errors"
	"log"
	"strings"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/elocode/backend/internal/auth"
	"github.com/elocode/backend/internal/database"
	"github.com/elocode/backend/internal/queue"
	"github.com/elocode/backend/internal/sandbox"
	"github.com/elocode/backend/internal/ws"
)

const maxBodySize = 2 << 20

// Server holds everything the handlers need.
type Server struct {
	Store          database.Store
	StorageName    string // shown in the health check
	Hub            *ws.Hub
	Router         *queue.Router
	Anonymizer     Anonymizer
	Sandbox        *sandbox.Runner
	Tokens         *auth.Tokens
	AllowedOrigins string // comma-separated
	TrustedProxies string // comma-separated addresses that may set X-Real-IP
	RedisStatus    func() string
}

// App builds the HTTP application with all routes.
func (s *Server) App() *fiber.App {
	config := fiber.Config{
		AppName:               "EloCode API",
		BodyLimit:             maxBodySize,
		DisableStartupMessage: true,
		ErrorHandler:          handleError,
		// Without this, strings from c.Params and c.Query point into a buffer
		// that later requests overwrite, corrupting anything we stored.
		Immutable: true,
	}
	if s.TrustedProxies != "" {
		// Otherwise every visitor seems to come from the proxy and shares its limits.
		config.EnableTrustedProxyCheck = true
		config.TrustedProxies = strings.Split(strings.ReplaceAll(s.TrustedProxies, " ", ""), ",")
		config.ProxyHeader = "X-Real-IP"
	}
	app := fiber.New(config)

	app.Use(recover.New())
	app.Use(logger.New(logger.Config{Format: "${time} | ${status} | ${latency} | ${method} ${path}\n"}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: s.AllowedOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, OPTIONS",
	}))

	app.Get("/health", s.health)
	app.Get("/ws", s.upgradeWebSocket, websocket.New(s.serveWebSocket))

	api := app.Group("/api", s.identify)
	api.Post("/auth/register", perMinute(10), s.register)
	api.Post("/auth/login", perMinute(10), s.login)
	api.Get("/me", requireUser, s.getMe)

	api.Get("/users/:id", s.getProfile)
	api.Get("/users/:id/elo-history", s.getEloHistory)
	api.Get("/leaderboard", s.getLeaderboard)
	api.Get("/stats", s.getStats)

	api.Get("/questions", s.listQuestions)
	api.Post("/questions", requireUser, s.createQuestion)
	api.Get("/questions/:id", s.getQuestion)
	api.Post("/questions/:id/answers", requireUser, s.createAnswer)
	api.Post("/answers/:id/accept", requireUser, s.acceptAnswer)
	api.Post("/answers/:id/vote", requireUser, s.voteAnswer)

	api.Get("/queue/status", s.getQueueStatus)
	api.Get("/queue/experts", s.getExperts)
	api.Get("/queue/history", s.getMatchHistory)
	api.Post("/queue/join", requireUser, s.joinExpertPool)
	api.Post("/queue/leave", requireUser, s.leaveExpertPool)
	api.Get("/matchmaker/info", s.getMatchInfo)

	api.Post("/anonymize", perMinute(120), s.anonymize)
	api.Get("/anonymizer/health", s.anonymizerHealth)
	api.Get("/sandbox", s.getSandboxStatus)
	api.Post("/sandbox/execute", requireUser, perMinute(20), s.runCode)
	return app
}

// perMinute limits how often one address may call a route: guessing passwords and
// keeping the anonymizer busy both take many requests.
func perMinute(requests int) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        requests,
		Expiration: time.Minute,
		LimitReached: func(*fiber.Ctx) error {
			return fiber.NewError(fiber.StatusTooManyRequests, "too many attempts, please wait a minute")
		},
	})
}

func (s *Server) health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"service": "elocode-api",
		"version": "0.3.0",
		"storage": s.StorageName,
		"redis":   s.RedisStatus(),
		"sandbox": s.Sandbox.Enabled(),
		"online":  s.Hub.OnlineCount(),
	})
}

// --- Errors ---

// handleError turns any error returned by a handler into a JSON response.
// Rejected requests explain themselves; internal errors are only logged.
func handleError(c *fiber.Ctx, err error) error {
	status, message := fiber.StatusInternalServerError, "something went wrong on the server"

	var fiberErr *fiber.Error
	var ruleErr *database.RuleError
	switch {
	case errors.As(err, &fiberErr):
		status, message = fiberErr.Code, fiberErr.Message
	case errors.As(err, &ruleErr):
		status, message = statusFor(ruleErr.Kind), ruleErr.Message
	default:
		log.Printf("[API] %s %s: %v", c.Method(), c.Path(), err)
	}
	return c.Status(status).JSON(fiber.Map{"error": message})
}

func statusFor(kind error) int {
	switch kind {
	case database.ErrNotFound:
		return fiber.StatusNotFound
	case database.ErrConflict:
		return fiber.StatusConflict
	case database.ErrForbidden:
		return fiber.StatusForbidden
	default:
		return fiber.StatusBadRequest
	}
}

func badRequest(message string) error {
	return fiber.NewError(fiber.StatusBadRequest, message)
}

func parseBody(c *fiber.Ctx, out any) error {
	if err := c.BodyParser(out); err != nil {
		return badRequest("invalid request body")
	}
	return nil
}

// --- Who is asking ---

// identify remembers who sent the request. A missing or invalid token means a
// signed-out visitor; routes that need a user add requireUser.
func (s *Server) identify(c *fiber.Ctx) error {
	token, ok := strings.CutPrefix(c.Get(fiber.HeaderAuthorization), "Bearer ")
	if ok {
		s.setUser(c, token)
	}
	return c.Next()
}

func (s *Server) setUser(c *fiber.Ctx, token string) {
	if claims, err := s.Tokens.Verify(token); err == nil {
		c.Locals("userID", claims.UserID)
		c.Locals("username", claims.Username)
	}
}

func requireUser(c *fiber.Ctx) error {
	if currentUserID(c) == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "please sign in")
	}
	return c.Next()
}

// currentUserID returns "" for signed-out visitors.
func currentUserID(c *fiber.Ctx) string {
	id, _ := c.Locals("userID").(string)
	return id
}

// --- WebSocket ---

// upgradeWebSocket reads the token from the query string, because browsers cannot
// set headers on a WebSocket. The request log only contains the path.
func (s *Server) upgradeWebSocket(c *fiber.Ctx) error {
	if !websocket.IsWebSocketUpgrade(c) {
		return fiber.ErrUpgradeRequired
	}
	if token := c.Query("token"); token != "" {
		s.setUser(c, token)
	}
	return c.Next()
}

func (s *Server) serveWebSocket(conn *websocket.Conn) {
	id, _ := conn.Locals("userID").(string)
	name, _ := conn.Locals("username").(string)
	s.Hub.Serve(conn, ws.Identity{UserID: id, Username: name})
}
