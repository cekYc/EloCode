package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// --- Config (persisted at ~/.elocode/config.json) ---

type Config struct {
	APIBase  string `json:"apiBase"`
	WebBase  string `json:"webBase"`
	Token    string `json:"token"`
	Username string `json:"username"`
}

func configPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".elocode", "config.json")
}

func loadConfig() *Config {
	c := &Config{
		APIBase: "http://localhost:8080/api",
		WebBase: "http://localhost:5173",
	}
	if data, err := os.ReadFile(configPath()); err == nil {
		_ = json.Unmarshal(data, c)
	}
	if v := os.Getenv("ELOCODE_API"); v != "" {
		c.APIBase = v
	}
	if v := os.Getenv("ELOCODE_WEB"); v != "" {
		c.WebBase = v
	}
	if c.APIBase == "" {
		c.APIBase = "http://localhost:8080/api"
	}
	return c
}

func saveConfig(c *Config) error {
	if err := os.MkdirAll(filepath.Dir(configPath()), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0o600)
}

// --- HTTP client ---

type Client struct {
	cfg  *Config
	http *http.Client
}

func newClient() *Client {
	return &Client{cfg: loadConfig(), http: &http.Client{Timeout: 20 * time.Second}}
}

// do performs a JSON request. If out is non-nil the response body is decoded
// into it. API errors (status >= 400) are returned with the server's message.
func (c *Client) do(method, path string, body, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.cfg.APIBase+path, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach EloCode API at %s: %w", c.cfg.APIBase, err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		if e.Error == "" {
			e.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return errors.New(e.Error)
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

func (c *Client) requireAuth() error {
	if c.cfg.Token == "" {
		return errors.New("not logged in — run 'elocode login' first")
	}
	return nil
}

// --- API DTOs (subset of the backend models) ---

type User struct {
	Username  string `json:"username"`
	GlobalElo int    `json:"globalElo"`
	Rank      string `json:"rank"`
}

type authResp struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type Answer struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Explanation string `json:"explanation"`
	IsAccepted  bool   `json:"isAccepted"`
	Upvotes     int    `json:"upvotes"`
	Author      *User  `json:"author"`
}

type Question struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Language    string   `json:"language"`
	Difficulty  string   `json:"difficulty"`
	Bounty      int      `json:"bounty"`
	Status      string   `json:"status"`
	AnswerCount int      `json:"answerCount"`
	Answers     []Answer `json:"answers"`
	Author      *User    `json:"author"`
}

type anonResult struct {
	AnonymizedCode        string        `json:"anonymized_code"`
	SecretsRedacted       int           `json:"secrets_redacted"`
	IdentifiersAnonymized int           `json:"identifiers_anonymized"`
	NameMappings          []nameMapping `json:"name_mappings"`
	VisibleNames          []string      `json:"visible_names"`
}

// anonymize returns what reviewers will see, and how to undo the renaming.
func (c *Client) anonymize(code, lang string, names nameChoices) (*anonResult, error) {
	var result anonResult
	err := c.do("POST", "/anonymize", map[string]any{
		"code": code, "language": lang,
		"anonymize_names": true, "redact_secrets": true, "strip_comments": false,
		"include_mappings": true, "keep_names": names.keep, "hide_names": names.hide,
	}, &result)
	return &result, err
}

// --- Helpers ---

// extractLines returns the inclusive 1-indexed line range "start-end" (or a
// single line "n") from source.
func extractLines(source, spec string) (string, error) {
	all := strings.Split(source, "\n")
	var start, end int
	var err error

	if strings.Contains(spec, "-") {
		parts := strings.SplitN(spec, "-", 2)
		if start, err = strconv.Atoi(strings.TrimSpace(parts[0])); err != nil {
			return "", fmt.Errorf("invalid line range %q", spec)
		}
		if end, err = strconv.Atoi(strings.TrimSpace(parts[1])); err != nil {
			return "", fmt.Errorf("invalid line range %q", spec)
		}
	} else {
		if start, err = strconv.Atoi(strings.TrimSpace(spec)); err != nil {
			return "", fmt.Errorf("invalid line number %q", spec)
		}
		end = start
	}

	if start < 1 || end < start || start > len(all) {
		return "", fmt.Errorf("line range %d-%d out of bounds (file has %d lines)", start, end, len(all))
	}
	if end > len(all) {
		end = len(all)
	}
	return strings.Join(all[start-1:end], "\n"), nil
}

// detectLang guesses the language from a file extension.
func detectLang(file string) string {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".go":
		return "go"
	case ".rs":
		return "rust"
	case ".py":
		return "python"
	case ".js", ".jsx", ".mjs":
		return "javascript"
	case ".ts", ".tsx":
		return "typescript"
	case ".cpp", ".cc", ".cxx", ".hpp", ".hh":
		return "c++"
	case ".c", ".h":
		return "c"
	case ".java":
		return "java"
	default:
		return ""
	}
}
