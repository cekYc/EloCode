package api

import (
	"strings"

	"github.com/elocode/backend/internal/models"
)

// inferDifficulty estimates a question's difficulty from code size, AST
// structure (when available), and a per-language weight. This replaces
// author-declared difficulty so it can't be gamed for easy Elo.
func inferDifficulty(code, language string, ast *ASTSummary) models.DifficultyLevel {
	score := float64(nonEmptyLineCount(code))
	if ast != nil {
		score += float64(ast.Functions)*8 +
			float64(ast.Types)*12 +
			float64(ast.TotalIdentifiers)*1.5
	}
	score *= languageWeight(language)

	switch {
	case score < 45:
		return models.DiffEasy
	case score < 110:
		return models.DiffMedium
	case score < 220:
		return models.DiffHard
	default:
		return models.DiffExpert
	}
}

func nonEmptyLineCount(code string) int {
	n := 0
	for _, line := range strings.Split(code, "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}

// languageWeight gives systems / low-level languages a higher difficulty
// weight than scripting languages.
func languageWeight(language string) float64 {
	switch strings.ToLower(language) {
	case "c", "c++", "cpp", "rust", "assembly", "asm":
		return 1.4
	case "go", "java", "kotlin", "scala", "c#", "csharp", "swift":
		return 1.15
	default: // python, javascript, typescript, ruby, …
		return 1.0
	}
}
