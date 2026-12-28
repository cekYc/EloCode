package models

import "strings"

var languageAliases = map[string]string{
	"cpp": "c++", "cxx": "c++",
	"golang": "go",
	"js":     "javascript", "node": "javascript",
	"ts": "typescript",
	"py": "python", "python3": "python",
	"rs": "rust",
}

// NormalizeLanguage maps the different spellings of a language to one name, so
// ratings, filters and matchmaking always agree on it.
func NormalizeLanguage(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if canonical, ok := languageAliases[name]; ok {
		return canonical
	}
	return name
}

func NormalizeLanguages(names []string) []string {
	seen := make(map[string]bool, len(names))
	result := make([]string, 0, len(names))
	for _, name := range names {
		if name = NormalizeLanguage(name); name != "" && !seen[name] {
			seen[name] = true
			result = append(result, name)
		}
	}
	return result
}
