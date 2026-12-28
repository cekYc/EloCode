package api

import (
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"

	"github.com/elocode/backend/internal/database"
	"github.com/elocode/backend/internal/models"
)

const (
	maxTitle       = 200
	maxDescription = 10_000
	maxTags        = 8
	maxNameChoices = 500
	defaultPerPage = 20
	maxPerPage     = 100
)

func (s *Server) createQuestion(c *fiber.Ctx) error {
	var req models.CreateQuestionReq
	if err := parseBody(c, &req); err != nil {
		return err
	}
	q := &models.Question{
		AuthorID: currentUserID(c),
		Code:     req.Code,
		Language: models.NormalizeLanguage(req.Language),
		Tags:     cleanTags(req.Tags),
		Bounty:   req.Bounty,
	}
	title, description := strings.TrimSpace(req.Title), strings.TrimSpace(req.Description)
	switch {
	case title == "" || strings.TrimSpace(q.Code) == "" || q.Language == "":
		return badRequest("title, code, and language are required")
	case utf8.RuneCountInString(title) > maxTitle:
		return badRequest("title must be at most 200 characters")
	case utf8.RuneCountInString(description) > maxDescription:
		return badRequest("description must be at most 10,000 characters")
	case len(req.KeepNames)+len(req.HideNames) > maxNameChoices:
		return badRequest("too many names to keep or hide")
	}

	// Mask everything before storing or sharing it. When that is impossible the
	// question is refused: nobody could read it, and its bounty would be stuck.
	masked, err := s.Anonymizer.Anonymize(AnonymizeRequest{
		Code: q.Code, Language: q.Language,
		Config: AnonymizeConfig{
			AnonymizeNames: true, RedactSecrets: true,
			KeepNames: req.KeepNames, HideNames: req.HideNames,
			Texts: []string{title, description},
		},
	})
	if err != nil {
		return anonymizerFailed(err)
	}
	if len(masked.Texts) != 2 {
		return anonymizerFailed(errors.New("the title and description were not masked"))
	}
	q.AnonymizedCode = masked.AnonymizedCode
	q.Title, q.Description = masked.Texts[0], masked.Texts[1]

	// The server rates the difficulty, so nobody can label an easy question
	// "expert" to give away Elo.
	q.Difficulty = inferDifficulty(q.Code, q.Language, masked.ASTSummary)

	if err := s.Store.CreateQuestion(q); err != nil {
		return err
	}
	log.Printf("[API] Question %s created: %s, %s, %d secrets redacted", q.ID, q.Language, q.Difficulty, masked.SecretsRedacted)

	if q.Author, err = s.Store.GetUserByID(q.AuthorID); err != nil {
		return err
	}
	s.Hub.Broadcast(models.WSEvent{Type: models.WSEventNewQuestion, Payload: visibleTo(q, "")})
	s.Router.Enqueue(q)
	return c.Status(fiber.StatusCreated).JSON(visibleTo(q, q.AuthorID))
}

func cleanTags(tags []string) []string {
	clean := []string{}
	for _, tag := range tags {
		if tag = strings.TrimSpace(tag); tag != "" && len(tag) <= 40 && len(clean) < maxTags {
			clean = append(clean, tag)
		}
	}
	return clean
}

func (s *Server) listQuestions(c *fiber.Ctx) error {
	perPage := c.QueryInt("perPage", defaultPerPage)
	if perPage < 1 || perPage > maxPerPage {
		perPage = defaultPerPage
	}
	page, err := s.Store.ListQuestions(database.QuestionFilter{
		Language: models.NormalizeLanguage(c.Query("language")),
		Status:   c.Query("status"),
		Page:     max(1, c.QueryInt("page", 1)),
		PerPage:  perPage,
	})
	if err != nil {
		return err
	}
	for i, q := range page.Data {
		page.Data[i] = visibleTo(q, currentUserID(c))
	}
	return c.JSON(page)
}

func (s *Server) getQuestion(c *fiber.Ctx) error {
	q, err := s.Store.GetQuestion(c.Params("id"))
	if err != nil {
		return err
	}
	viewer := currentUserID(c)
	// Views raise the Elo reward (see eloFactor), so authors cannot add their own.
	if viewer != q.AuthorID {
		if err := s.Store.RecordView(q.ID); err != nil {
			return err
		}
		q.ViewCount++
	}
	return c.JSON(visibleTo(q, viewer))
}

// visibleTo returns the question as the given viewer may see it: only the author
// gets the original code, and nobody gets other people's private fields.
func visibleTo(q *models.Question, viewerID string) *models.Question {
	view := *q
	if viewerID == "" || viewerID != q.AuthorID {
		view.Code = ""
	}
	view.Author = q.Author.Public()
	view.MatchedExpert = q.MatchedExpert.Public()
	if q.Answers != nil {
		view.Answers = make([]models.Answer, len(q.Answers))
		for i, a := range q.Answers {
			a.Author = a.Author.Public()
			view.Answers[i] = a
		}
	}
	return &view
}

// --- Answers ---

func (s *Server) createAnswer(c *fiber.Ctx) error {
	var req models.CreateAnswerReq
	if err := parseBody(c, &req); err != nil {
		return err
	}
	if strings.TrimSpace(req.Code) == "" && strings.TrimSpace(req.Explanation) == "" {
		return badRequest("write some code or an explanation")
	}
	answer := &models.Answer{
		QuestionID:  c.Params("id"),
		AuthorID:    currentUserID(c),
		Code:        req.Code,
		Explanation: strings.TrimSpace(req.Explanation),
	}
	if err := s.Store.CreateAnswer(answer); err != nil {
		return err
	}
	author, err := s.Store.GetUserByID(answer.AuthorID)
	if err != nil {
		return err
	}
	answer.Author = author.Public()
	s.Hub.Broadcast(models.WSEvent{Type: models.WSEventNewAnswer, Payload: answer})
	return c.Status(fiber.StatusCreated).JSON(answer)
}

func (s *Server) acceptAnswer(c *fiber.Ctx) error {
	answerID := c.Params("id")
	questionID, reward, err := s.Store.AcceptAnswer(answerID, currentUserID(c))
	if err != nil {
		return err
	}
	s.Router.Complete(questionID)

	if reward != nil {
		log.Printf("[Elo] %s: %s %d -> %d, bounty %d", reward.SolverID, reward.Language, reward.OldElo, reward.NewElo, reward.BountyAwarded)
		s.Hub.SendToUser(reward.SolverID, models.WSEvent{Type: models.WSEventEloUpdate, Payload: reward})
	}
	s.Hub.Broadcast(models.WSEvent{
		Type:    models.WSEventAnswerAccepted,
		Payload: fiber.Map{"questionId": questionID, "answerId": answerID, "reward": reward},
	})
	return c.JSON(fiber.Map{"status": "accepted", "reward": reward})
}

func (s *Server) voteAnswer(c *fiber.Ctx) error {
	direction := c.Query("type", "up")
	if direction != "up" && direction != "down" {
		return badRequest("vote type must be up or down")
	}
	result, err := s.Store.VoteAnswer(c.Params("id"), currentUserID(c), direction == "up")
	if err != nil {
		return err
	}
	return c.JSON(result)
}
