package api

import (
	"log"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/contrib/websocket"

	"github.com/elocode/backend/internal/auth"
	"github.com/elocode/backend/internal/database"
	"github.com/elocode/backend/internal/matchmaker"
	"github.com/elocode/backend/internal/models"
	"github.com/elocode/backend/internal/ws"
)

type Handler struct {
	store      *database.Store
	hub        *ws.Hub
	anonymizer *AnonymizerClient
}

func NewHandler(store *database.Store, hub *ws.Hub) *Handler {
	return &Handler{store: store, hub: hub, anonymizer: NewAnonymizerClient()}
}

// --- Middleware ---

func (h *Handler) AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" {
			return c.Status(401).JSON(fiber.Map{"error": "missing authorization header"})
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := auth.ValidateToken(tokenStr)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
		}

		c.Locals("userID", claims.UserID)
		c.Locals("username", claims.Username)
		return c.Next()
	}
}

func (h *Handler) OptionalAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header != "" {
			tokenStr := strings.TrimPrefix(header, "Bearer ")
			claims, err := auth.ValidateToken(tokenStr)
			if err == nil {
				c.Locals("userID", claims.UserID)
				c.Locals("username", claims.Username)
			}
		}
		return c.Next()
	}
}

// --- Auth Endpoints ---

func (h *Handler) Register(c *fiber.Ctx) error {
	var req models.RegisterReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{"error": "all fields are required"})
	}

	if len(req.Password) < 6 {
		return c.Status(400).JSON(fiber.Map{"error": "password must be at least 6 characters"})
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "internal error"})
	}

	user, err := h.store.CreateUser(req.Username, req.Email, hash)
	if err != nil {
		return c.Status(409).JSON(fiber.Map{"error": err.Error()})
	}

	token, err := auth.GenerateToken(user.ID, user.Username)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate token"})
	}

	return c.Status(201).JSON(models.AuthResponse{Token: token, User: user})
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req models.LoginReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	user, err := h.store.GetUserByEmail(req.Email)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	token, err := auth.GenerateToken(user.ID, user.Username)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate token"})
	}

	return c.JSON(models.AuthResponse{Token: token, User: user})
}

// --- User Endpoints ---

func (h *Handler) GetProfile(c *fiber.Ctx) error {
	id := c.Params("id")
	user, err := h.store.GetUserByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}
	return c.JSON(user)
}

func (h *Handler) GetMe(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	user, err := h.store.GetUserByID(userID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}
	return c.JSON(user)
}

func (h *Handler) GetEloHistory(c *fiber.Ctx) error {
	id := c.Params("id")
	history := h.store.GetEloHistory(id)
	if history == nil {
		history = []models.EloChange{}
	}
	return c.JSON(history)
}

// --- Question Endpoints ---

func (h *Handler) CreateQuestion(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	var req models.CreateQuestionReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Title == "" || req.Code == "" || req.Language == "" {
		return c.Status(400).JSON(fiber.Map{"error": "title, code, and language are required"})
	}

	q := &models.Question{
		AuthorID:    userID,
		Title:       req.Title,
		Description: req.Description,
		Code:        req.Code,
		Language:    req.Language,
		Tags:        req.Tags,
		Difficulty:  req.Difficulty,
		Bounty:      req.Bounty,
	}

	if err := h.store.CreateQuestion(q); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Broadcast new question event via WebSocket
	author, _ := h.store.GetUserByID(userID)
	q.Author = author
	h.hub.BroadcastEvent(models.WSEvent{
		Type:    models.WSEventNewQuestion,
		Payload: q,
	})

	return c.Status(201).JSON(q)
}

func (h *Handler) GetQuestions(c *fiber.Ctx) error {
	language := c.Query("language", "")
	status := c.Query("status", "")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("perPage", "20"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	result, err := h.store.GetQuestions(language, status, page, perPage)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(result)
}

func (h *Handler) GetQuestion(c *fiber.Ctx) error {
	id := c.Params("id")
	q, err := h.store.GetQuestionByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "question not found"})
	}
	return c.JSON(q)
}

// --- Answer Endpoints ---

func (h *Handler) CreateAnswer(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	questionID := c.Params("id")

	var req models.CreateAnswerReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Code == "" && req.Explanation == "" {
		return c.Status(400).JSON(fiber.Map{"error": "code or explanation is required"})
	}

	answer := &models.Answer{
		QuestionID:  questionID,
		AuthorID:    userID,
		Code:        req.Code,
		Explanation: req.Explanation,
	}

	if err := h.store.CreateAnswer(answer); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Broadcast event
	author, _ := h.store.GetUserByID(userID)
	answer.Author = author
	h.hub.BroadcastEvent(models.WSEvent{
		Type:    models.WSEventNewAnswer,
		Payload: answer,
	})

	return c.Status(201).JSON(answer)
}

func (h *Handler) AcceptAnswer(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	answerID := c.Params("answerId")

	if err := h.store.AcceptAnswer(answerID, userID); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// Calculate and apply Elo changes
	// In a full implementation, this would use the matchmaker package
	log.Printf("[Elo] Answer %s accepted by user %s", answerID, userID)

	h.hub.BroadcastEvent(models.WSEvent{
		Type:    models.WSEventAnswerAccepted,
		Payload: fiber.Map{"answerId": answerID},
	})

	return c.JSON(fiber.Map{"status": "accepted"})
}

func (h *Handler) VoteAnswer(c *fiber.Ctx) error {
	answerID := c.Params("answerId")
	voteType := c.Query("type", "up")

	upvote := voteType == "up"
	if err := h.store.VoteAnswer(answerID, upvote); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"status": "voted"})
}

// --- Leaderboard ---

func (h *Handler) GetLeaderboard(c *fiber.Ctx) error {
	language := c.Query("language", "global")
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	if limit < 1 || limit > 100 {
		limit = 50
	}

	entries := h.store.GetLeaderboard(language, limit)
	return c.JSON(entries)
}

// --- Stats ---

func (h *Handler) GetStats(c *fiber.Ctx) error {
	users := h.store.GetAllUsers()
	questions, _ := h.store.GetQuestions("", "", 1, 1000)

	totalSolved := 0
	for _, u := range users {
		totalSolved += u.Stats.QuestionsSolved
	}

	languages := make(map[string]int)
	if qData, ok := questions.Data.([]*models.Question); ok {
		for _, q := range qData {
			languages[q.Language]++
		}
	}

	return c.JSON(fiber.Map{
		"totalUsers":     len(users),
		"totalQuestions": questions.Total,
		"totalSolved":    totalSolved,
		"onlineNow":      h.hub.GetOnlineCount(),
		"languages":      languages,
	})
}

// --- WebSocket ---

func (h *Handler) HandleWebSocket(c *websocket.Conn) {
	userID := c.Query("userId", "anonymous")
	h.hub.HandleConnection(c, userID)
}

// --- Matchmaker Info ---
func (h *Handler) GetMatchInfo(c *fiber.Ctx) error {
	difficulty := c.Query("difficulty", "medium")
	elo, _ := strconv.Atoi(c.Query("elo", "1200"))

	diffElo := matchmaker.DifficultyToElo(difficulty)
	score := matchmaker.ExpertMatchScore(elo, diffElo)
	shouldRoute := matchmaker.ShouldRouteToUser(elo, 0, difficulty)
	delta := matchmaker.CalculateEloChange(elo, diffElo, 1.0, 50)

	return c.JSON(fiber.Map{
		"difficultyElo":     diffElo,
		"matchScore":        score,
		"shouldRoute":       shouldRoute,
		"potentialEloDelta": delta,
	})
}

// --- Anonymizer Proxy ---

func (h *Handler) AnonymizeCode(c *fiber.Ctx) error {
	var req struct {
		Code          string `json:"code"`
		Language      string `json:"language"`
		AnonymizeNames bool  `json:"anonymize_names"`
		RedactSecrets  bool  `json:"redact_secrets"`
		StripComments  bool  `json:"strip_comments"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Code == "" {
		return c.Status(400).JSON(fiber.Map{"error": "code is required"})
	}

	result, err := h.anonymizer.Anonymize(req.Code, req.Language, req.AnonymizeNames, req.RedactSecrets, req.StripComments)
	if err != nil {
		log.Printf("[Anonymizer] Error: %v", err)
		return c.Status(503).JSON(fiber.Map{"error": "anonymizer service unavailable", "details": err.Error()})
	}

	return c.JSON(result)
}

func (h *Handler) AnonymizerHealth(c *fiber.Ctx) error {
	ok := h.anonymizer.HealthCheck()
	return c.JSON(fiber.Map{
		"anonymizer": ok,
	})
}
