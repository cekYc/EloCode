package api

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"

	"github.com/elocode/backend/internal/models"
	"github.com/elocode/backend/internal/sandbox"
)

// --- Anonymizer ---

func (s *Server) anonymize(c *fiber.Ctx) error {
	var req struct {
		Code     string `json:"code"`
		Language string `json:"language"`
		AnonymizeConfig
	}
	if err := parseBody(c, &req); err != nil {
		return err
	}
	if req.Code == "" {
		return badRequest("code is required")
	}
	result, err := s.Anonymizer.Anonymize(AnonymizeRequest{
		Code: req.Code, Language: models.NormalizeLanguage(req.Language), Config: req.AnonymizeConfig,
	})
	if err != nil {
		return anonymizerFailed(err)
	}
	return c.JSON(result)
}

func (s *Server) anonymizerHealth(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"anonymizer": s.Anonymizer.Healthy()})
}

// redact removes secrets from plain text and returns how many it found.
func (s *Server) redact(text string) (string, int, error) {
	if text == "" {
		return "", 0, nil
	}
	result, err := s.Anonymizer.Anonymize(AnonymizeRequest{
		Code: text, Language: "text", Config: AnonymizeConfig{RedactSecrets: true},
	})
	if err != nil {
		return "", 0, err
	}
	return result.AnonymizedCode, result.SecretsRedacted, nil
}

func anonymizerFailed(err error) error {
	var refused *ErrNotMaskable
	if errors.As(err, &refused) {
		return fiber.NewError(fiber.StatusUnprocessableEntity, refused.Message)
	}
	log.Printf("[Anonymizer] %v", err)
	return fiber.NewError(fiber.StatusServiceUnavailable,
		"the anonymizer service is not available, so nothing was shared; please try again later")
}

// --- Running code ---

func (s *Server) getSandboxStatus(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"enabled": s.Sandbox.Enabled()})
}

func (s *Server) runCode(c *fiber.Ctx) error {
	var req struct {
		Code     string `json:"code"`
		Language string `json:"language"`
	}
	if err := parseBody(c, &req); err != nil {
		return err
	}
	if req.Code == "" {
		return badRequest("code is required")
	}

	result, err := s.Sandbox.Run(c.UserContext(), req.Code, models.NormalizeLanguage(req.Language))
	switch {
	case errors.Is(err, sandbox.ErrDisabled):
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	case errors.Is(err, sandbox.ErrUnsupported):
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	case err != nil:
		return err
	}

	// Output may contain secrets too. If it cannot be checked it is not shown.
	for _, output := range []*string{&result.Stdout, &result.Stderr} {
		clean, redacted, err := s.redact(*output)
		if err != nil {
			return anonymizerFailed(err)
		}
		*output = clean
		result.SecretsRedacted += redacted
	}
	return c.JSON(result)
}
