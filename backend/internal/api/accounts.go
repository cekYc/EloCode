package api

import (
	"net/mail"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/elocode/backend/internal/auth"
	"github.com/elocode/backend/internal/models"
)

const (
	minPassword = 6
	maxPassword = 72 // bcrypt ignores everything after this many bytes
)

var validUsername = regexp.MustCompile(`^[\p{L}\p{N}_.-]{2,32}$`)

func (s *Server) register(c *fiber.Ctx) error {
	var req models.RegisterReq
	if err := parseBody(c, &req); err != nil {
		return err
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	if !validUsername.MatchString(req.Username) {
		return badRequest("username must be 2 to 32 letters, digits, dots, dashes or underscores")
	}
	if address, err := mail.ParseAddress(req.Email); err != nil || address.Address != req.Email {
		return badRequest("enter a valid email address")
	}
	if len(req.Password) < minPassword {
		return badRequest("password must be at least 6 characters")
	}
	if len(req.Password) > maxPassword {
		return badRequest("password is too long")
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return err
	}
	user, err := s.Store.CreateUser(req.Username, req.Email, hash)
	if err != nil {
		return err
	}
	return s.signIn(c.Status(fiber.StatusCreated), user)
}

func (s *Server) login(c *fiber.Ctx) error {
	var req models.LoginReq
	if err := parseBody(c, &req); err != nil {
		return err
	}
	user, err := s.Store.GetUserByEmail(strings.TrimSpace(req.Email))
	if err != nil || !auth.CheckPassword(req.Password, user.PasswordHash) {
		return fiber.NewError(fiber.StatusUnauthorized, "wrong email or password")
	}
	return s.signIn(c, user)
}

func (s *Server) signIn(c *fiber.Ctx, user *models.User) error {
	token, err := s.Tokens.Issue(user.ID, user.Username)
	if err != nil {
		return err
	}
	return c.JSON(models.AuthResponse{Token: token, User: user})
}

func (s *Server) getMe(c *fiber.Ctx) error {
	user, err := s.Store.GetUserByID(currentUserID(c))
	if err != nil {
		// The token outlived the account, e.g. after an in-memory server restarted.
		return fiber.NewError(fiber.StatusUnauthorized, "please sign in again")
	}
	return c.JSON(user)
}

func (s *Server) getProfile(c *fiber.Ctx) error {
	user, err := s.Store.GetUserByID(c.Params("id"))
	if err != nil {
		return err
	}
	return c.JSON(user.Public())
}

func (s *Server) getEloHistory(c *fiber.Ctx) error {
	history, err := s.Store.GetEloHistory(c.Params("id"))
	if err != nil {
		return err
	}
	return c.JSON(history)
}

func (s *Server) getLeaderboard(c *fiber.Ctx) error {
	entries, err := s.Store.GetLeaderboard(
		models.NormalizeLanguage(c.Query("language", "global")), limitParam(c, 50, 100))
	if err != nil {
		return err
	}
	return c.JSON(entries)
}

func (s *Server) getStats(c *fiber.Ctx) error {
	stats, err := s.Store.GetStats()
	if err != nil {
		return err
	}
	return c.JSON(struct {
		*models.PlatformStats
		OnlineNow int `json:"onlineNow"`
	}{stats, s.Hub.OnlineCount()})
}

// limitParam reads ?limit=, falling back when it is missing or out of range.
func limitParam(c *fiber.Ctx, fallback, max int) int {
	if limit := c.QueryInt("limit"); limit >= 1 && limit <= max {
		return limit
	}
	return fallback
}
