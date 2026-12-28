package api

import (
	"github.com/gofiber/fiber/v2"

	"github.com/elocode/backend/internal/matchmaker"
	"github.com/elocode/backend/internal/models"
	"github.com/elocode/backend/internal/queue"
)

func (s *Server) getQueueStatus(c *fiber.Ctx) error {
	stats := s.Router.Stats()
	return c.JSON(fiber.Map{
		"pending":        stats.TotalPending,
		"matched":        stats.TotalMatched,
		"avgWaitSeconds": int(stats.AvgWaitSeconds),
		"items":          s.Router.Items(),
		"experts":        s.Router.Experts(),
		"matchesToday":   s.Router.MatchesToday(),
		"redisStreams":   s.Router.RedisStats(),
	})
}

func (s *Server) getExperts(c *fiber.Ctx) error {
	experts := s.Router.Experts()
	return c.JSON(fiber.Map{"experts": experts, "total": len(experts)})
}

func (s *Server) getMatchHistory(c *fiber.Ctx) error {
	matches := s.Router.History(limitParam(c, 50, 200))
	return c.JSON(fiber.Map{"matches": matches, "total": len(matches)})
}

func (s *Server) joinExpertPool(c *fiber.Ctx) error {
	var req struct {
		Languages []string `json:"languages"`
	}
	if err := parseBody(c, &req); err != nil {
		return err
	}
	languages := models.NormalizeLanguages(req.Languages)
	if len(languages) == 0 {
		return badRequest("choose at least one language")
	}
	user, err := s.Store.GetUserByID(currentUserID(c))
	if err != nil {
		return err
	}
	s.Router.JoinPool(queue.Expert{
		UserID:    user.ID,
		Username:  user.Username,
		Languages: languages,
		Ratings:   user.EloRatings,
		GlobalElo: user.GlobalElo,
	})
	s.Hub.Broadcast(models.WSEvent{Type: models.WSEventQueueUpdate})
	return c.JSON(fiber.Map{"status": "joined", "languages": languages})
}

func (s *Server) leaveExpertPool(c *fiber.Ctx) error {
	s.Router.LeavePool(currentUserID(c))
	s.Hub.Broadcast(models.WSEvent{Type: models.WSEventQueueUpdate})
	return c.JSON(fiber.Map{"status": "left"})
}

func (s *Server) getMatchInfo(c *fiber.Ctx) error {
	difficulty := c.Query("difficulty", "medium")
	elo := c.QueryInt("elo", 1200)
	target := matchmaker.DifficultyToElo(difficulty)
	return c.JSON(fiber.Map{
		"difficultyElo":     target,
		"matchScore":        matchmaker.ExpertMatchScore(elo, target),
		"shouldRoute":       matchmaker.ShouldRouteToUser(elo, 0, difficulty),
		"potentialEloDelta": matchmaker.CalculateEloChange(elo, target, 1.0, 50),
	})
}
