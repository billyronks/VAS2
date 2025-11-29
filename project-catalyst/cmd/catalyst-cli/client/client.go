package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client is the API client for the Catalyst Platform
type Client struct {
	baseURL    string
	apiKey     string
	tenantID   string
	httpClient *http.Client
}

// NewClient creates a new Catalyst API client
func NewClient(baseURL, apiKey, tenantID string) *Client {
	return &Client{
		baseURL:  baseURL,
		apiKey:   apiKey,
		tenantID: tenantID,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Workflow represents a workflow definition
type Workflow struct {
	ID          string                 `json:"id,omitempty"`
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Version     string                 `json:"version,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
	Nodes       []Node                 `json:"nodes"`
	Edges       []Edge                 `json:"edges"`
	Variables   map[string]interface{} `json:"variables,omitempty"`
	Settings    WorkflowSettings       `json:"settings,omitempty"`
	CreatedAt   time.Time              `json:"created_at,omitempty"`
	UpdatedAt   time.Time              `json:"updated_at,omitempty"`
	Status      string                 `json:"status,omitempty"`
}

// Node represents a workflow node
type Node struct {
	ID     string                 `json:"id"`
	Type   string                 `json:"type"`
	Name   string                 `json:"name"`
	Config map[string]interface{} `json:"config"`
	X      int                    `json:"x,omitempty"`
	Y      int                    `json:"y,omitempty"`
}

// Edge represents a connection between nodes
type Edge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
	Label  string `json:"label,omitempty"`
}

// WorkflowSettings contains workflow execution settings
type WorkflowSettings struct {
	Timeout         int    `json:"timeout,omitempty"`
	MaxRetries      int    `json:"max_retries,omitempty"`
	ConcurrencyMode string `json:"concurrency_mode,omitempty"`
	ErrorHandling   string `json:"error_handling,omitempty"`
}

// Execution represents a workflow execution
type Execution struct {
	ID          string                 `json:"id"`
	WorkflowID  string                 `json:"workflow_id"`
	Status      string                 `json:"status"`
	Input       map[string]interface{} `json:"input,omitempty"`
	Output      map[string]interface{} `json:"output,omitempty"`
	Error       string                 `json:"error,omitempty"`
	StartedAt   time.Time              `json:"started_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    int64                  `json:"duration_ms,omitempty"`
}

// Template represents a workflow template
type Template struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	Icon        string   `json:"icon,omitempty"`
	Workflow    Workflow `json:"workflow"`
}

// Metrics represents workflow metrics
type Metrics struct {
	WorkflowID           string  `json:"workflow_id"`
	TotalExecutions      int64   `json:"total_executions"`
	SuccessfulExecutions int64   `json:"successful_executions"`
	FailedExecutions     int64   `json:"failed_executions"`
	AvgDurationMs        float64 `json:"avg_duration_ms"`
	P50DurationMs        float64 `json:"p50_duration_ms"`
	P95DurationMs        float64 `json:"p95_duration_ms"`
	P99DurationMs        float64 `json:"p99_duration_ms"`
	SuccessRate          float64 `json:"success_rate"`
}

// CreateWorkflow creates a new workflow
func (c *Client) CreateWorkflow(ctx context.Context, workflow *Workflow) (*Workflow, error) {
	var result Workflow
	if err := c.doRequest(ctx, "POST", "/api/v1/workflows", workflow, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateWorkflow updates an existing workflow
func (c *Client) UpdateWorkflow(ctx context.Context, id string, workflow *Workflow) (*Workflow, error) {
	var result Workflow
	path := fmt.Sprintf("/api/v1/workflows/%s", id)
	if err := c.doRequest(ctx, "PUT", path, workflow, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetWorkflow retrieves a workflow by ID
func (c *Client) GetWorkflow(ctx context.Context, id string) (*Workflow, error) {
	var result Workflow
	path := fmt.Sprintf("/api/v1/workflows/%s", id)
	if err := c.doRequest(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListWorkflows lists all workflows
func (c *Client) ListWorkflows(ctx context.Context, filters map[string]string) ([]Workflow, error) {
	var result []Workflow

	// Build query params
	params := url.Values{}
	for k, v := range filters {
		params.Add(k, v)
	}

	path := "/api/v1/workflows"
	if len(params) > 0 {
		path = fmt.Sprintf("%s?%s", path, params.Encode())
	}

	if err := c.doRequest(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteWorkflow deletes a workflow
func (c *Client) DeleteWorkflow(ctx context.Context, id string) error {
	path := fmt.Sprintf("/api/v1/workflows/%s", id)
	return c.doRequest(ctx, "DELETE", path, nil, nil)
}

// ExecuteWorkflow executes a workflow
func (c *Client) ExecuteWorkflow(ctx context.Context, id string, input map[string]interface{}) (*Execution, error) {
	var result Execution
	path := fmt.Sprintf("/api/v1/workflows/%s/execute", id)

	payload := map[string]interface{}{
		"input": input,
	}

	if err := c.doRequest(ctx, "POST", path, payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetExecution retrieves execution details
func (c *Client) GetExecution(ctx context.Context, id string) (*Execution, error) {
	var result Execution
	path := fmt.Sprintf("/api/v1/executions/%s", id)
	if err := c.doRequest(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetExecutionLogs retrieves execution logs
func (c *Client) GetExecutionLogs(ctx context.Context, id string) ([]LogEntry, error) {
	var result []LogEntry
	path := fmt.Sprintf("/api/v1/executions/%s/logs", id)
	if err := c.doRequest(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// LogEntry represents a log entry
type LogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	NodeID    string                 `json:"node_id,omitempty"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// GetWorkflowMetrics retrieves workflow metrics
func (c *Client) GetWorkflowMetrics(ctx context.Context, id string) (*Metrics, error) {
	var result Metrics
	path := fmt.Sprintf("/api/v1/workflows/%s/metrics", id)
	if err := c.doRequest(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ValidateWorkflow validates a workflow definition
func (c *Client) ValidateWorkflow(ctx context.Context, workflow *Workflow) (*ValidationResult, error) {
	var result ValidationResult
	if err := c.doRequest(ctx, "POST", "/api/v1/workflows/validate", workflow, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ValidationResult contains validation results
type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Errors []ValidationError `json:"errors,omitempty"`
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ListTemplates lists available workflow templates
func (c *Client) ListTemplates(ctx context.Context, category string) ([]Template, error) {
	var result []Template

	path := "/api/v1/templates"
	if category != "" {
		path = fmt.Sprintf("%s?category=%s", path, category)
	}

	if err := c.doRequest(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetTemplate retrieves a template by ID
func (c *Client) GetTemplate(ctx context.Context, id string) (*Template, error) {
	var result Template
	path := fmt.Sprintf("/api/v1/templates/%s", id)
	if err := c.doRequest(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GenerateWorkflowWithAI generates a workflow using AI
func (c *Client) GenerateWorkflowWithAI(ctx context.Context, prompt string) (*Workflow, error) {
	var result Workflow

	payload := map[string]interface{}{
		"prompt": prompt,
	}

	if err := c.doRequest(ctx, "POST", "/api/v1/ai/generate", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// OptimizeWorkflow optimizes a workflow using AI
func (c *Client) OptimizeWorkflow(ctx context.Context, id string) (*Workflow, error) {
	var result Workflow
	path := fmt.Sprintf("/api/v1/workflows/%s/optimize", id)
	if err := c.doRequest(ctx, "POST", path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ExplainWorkflow explains a workflow using AI
func (c *Client) ExplainWorkflow(ctx context.Context, id string) (string, error) {
	var result map[string]string
	path := fmt.Sprintf("/api/v1/workflows/%s/explain", id)
	if err := c.doRequest(ctx, "POST", path, nil, &result); err != nil {
		return "", err
	}
	return result["explanation"], nil
}

// doRequest performs an HTTP request
func (c *Client) doRequest(ctx context.Context, method, path string, body, result interface{}) error {
	var bodyReader io.Reader

	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("X-Tenant-ID", c.tenantID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	if result != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}
