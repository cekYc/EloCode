package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// AnonymizerClient communicates with the Rust anonymizer microservice
type AnonymizerClient struct {
	baseURL string
	client  *http.Client
}

type AnonymizeRequest struct {
	Code     string          `json:"code"`
	Language string          `json:"language"`
	Config   AnonymizeConfig `json:"config"`
}

type AnonymizeConfig struct {
	AnonymizeNames bool `json:"anonymize_names"`
	RedactSecrets  bool `json:"redact_secrets"`
	StripComments  bool `json:"strip_comments"`
}

type AnonymizeResponse struct {
	AnonymizedCode        string      `json:"anonymized_code"`
	Language              string      `json:"language"`
	SecretsRedacted       int         `json:"secrets_redacted"`
	SecretCategories      []string    `json:"secret_categories"`
	IdentifiersAnonymized int         `json:"identifiers_anonymized"`
	ASTParsed             bool        `json:"ast_parsed"`
	ASTSummary            *ASTSummary `json:"ast_summary"`
}

type ASTSummary struct {
	TotalIdentifiers int `json:"total_identifiers"`
	Functions        int `json:"functions"`
	Types            int `json:"types"`
	Variables        int `json:"variables"`
	CommentsStripped int `json:"comments_stripped"`
}

func NewAnonymizerClient() *AnonymizerClient {
	baseURL := os.Getenv("ANONYMIZER_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8090"
	}
	return &AnonymizerClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (ac *AnonymizerClient) Anonymize(code, language string, names, secrets, comments bool) (*AnonymizeResponse, error) {
	reqBody := AnonymizeRequest{
		Code:     code,
		Language: language,
		Config: AnonymizeConfig{
			AnonymizeNames: names,
			RedactSecrets:  secrets,
			StripComments:  comments,
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := ac.client.Post(ac.baseURL+"/api/anonymize", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("anonymizer service unavailable: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("anonymizer error (%d): %s", resp.StatusCode, string(body))
	}

	var result AnonymizeResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// HealthCheck verifies the anonymizer service is running
func (ac *AnonymizerClient) HealthCheck() bool {
	resp, err := ac.client.Get(ac.baseURL + "/health")
	if err != nil {
		log.Printf("[Anonymizer] Health check failed: %v", err)
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}
