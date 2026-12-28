package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxAnonymizerResponse = 8 << 20

// Anonymizer masks secrets and names in code.
type Anonymizer interface {
	Anonymize(req AnonymizeRequest) (*AnonymizeResponse, error)
	Healthy() bool
}

// AnonymizerClient talks to the Rust anonymizer service.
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
	// IncludeMappings also returns which name became which. Only pass this back to
	// the person who sent the code.
	IncludeMappings bool `json:"include_mappings"`
	// KeepNames stay readable and HideNames are always masked, whatever the rules say.
	KeepNames []string `json:"keep_names,omitempty"`
	HideNames []string `json:"hide_names,omitempty"`
	// HideWords are also replaced inside longer names: acme in refundAcmeOrder.
	HideWords []string `json:"hide_words,omitempty"`
	// KnownNames are replacements from earlier code, which are used again.
	KnownNames []NameMapping `json:"known_names,omitempty"`
	// Texts are shown next to the code and masked with the same names.
	Texts []string `json:"texts,omitempty"`
}

// ErrNotMaskable is code the anonymizer refuses. Its message is written for the user.
type ErrNotMaskable struct{ Message string }

func (e *ErrNotMaskable) Error() string { return e.Message }

type AnonymizeResponse struct {
	AnonymizedCode        string        `json:"anonymized_code"`
	Language              string        `json:"language"`
	SecretsRedacted       int           `json:"secrets_redacted"`
	SecretCategories      []string      `json:"secret_categories"`
	IdentifiersAnonymized int           `json:"identifiers_anonymized"`
	ASTParsed             bool          `json:"ast_parsed"`
	ASTSummary            *ASTSummary   `json:"ast_summary"`
	NameMappings          []NameMapping `json:"name_mappings,omitempty"`
	// VisibleNames may be the user's own but were left readable.
	VisibleNames []string `json:"visible_names"`
	Texts        []string `json:"texts"`
}

type NameMapping struct {
	Original   string `json:"original"`
	Anonymized string `json:"anonymized"`
}

type ASTSummary struct {
	TotalIdentifiers int `json:"total_identifiers"`
	Functions        int `json:"functions"`
	Types            int `json:"types"`
	Variables        int `json:"variables"`
	CommentsStripped int `json:"comments_stripped"`
}

func NewAnonymizerClient(baseURL string) *AnonymizerClient {
	return &AnonymizerClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (ac *AnonymizerClient) Anonymize(req AnonymizeRequest) (*AnonymizeResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}
	resp, err := ac.client.Post(ac.baseURL+"/api/anonymize", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("service unavailable: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAnonymizerResponse))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode == http.StatusUnprocessableEntity {
		var refusal struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(data, &refusal)
		return nil, &ErrNotMaskable{Message: refusal.Error}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, data)
	}
	var result AnonymizeResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

func (ac *AnonymizerClient) Healthy() bool {
	resp, err := ac.client.Get(ac.baseURL + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
