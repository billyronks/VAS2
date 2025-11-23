package executor

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// NodeExecutor executes a specific node type
type NodeExecutor interface {
	Execute(ctx context.Context, input map[string]interface{}, config map[string]interface{}) (interface{}, error)
	Type() string
	Validate(config map[string]interface{}) error
}

// NodeRegistry manages available node executors
type NodeRegistry struct {
	executors map[string]NodeExecutor
	mu        sync.RWMutex
}

// NewNodeRegistry creates a new node registry
func NewNodeRegistry() *NodeRegistry {
	registry := &NodeRegistry{
		executors: make(map[string]NodeExecutor),
	}

	// Register built-in nodes
	registry.RegisterDefaults()

	return registry
}

// Register registers a node executor
func (r *NodeRegistry) Register(executor NodeExecutor) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	nodeType := executor.Type()
	if _, exists := r.executors[nodeType]; exists {
		return fmt.Errorf("node type %s already registered", nodeType)
	}

	r.executors[nodeType] = executor
	return nil
}

// Get retrieves a node executor
func (r *NodeRegistry) Get(nodeType string) (NodeExecutor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	executor, exists := r.executors[nodeType]
	if !exists {
		return nil, fmt.Errorf("node type %s not found", nodeType)
	}

	return executor, nil
}

// List returns all registered node types
func (r *NodeRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	types := make([]string, 0, len(r.executors))
	for nodeType := range r.executors {
		types = append(types, nodeType)
	}

	return types
}

// RegisterDefaults registers built-in node executors
func (r *NodeRegistry) RegisterDefaults() {
	// Core nodes
	r.Register(&HTTPRequestNode{})
	r.Register(&TransformNode{})
	r.Register(&ConditionNode{})
	r.Register(&LogNode{})
	r.Register(&DelayNode{})

	// Messaging nodes
	r.Register(&WhatsAppSendNode{})
	r.Register(&TelegramSendNode{})
	r.Register(&EmailSendNode{})
	r.Register(&SMSSendNode{})

	// Database nodes
	r.Register(&DatabaseQueryNode{})
	r.Register(&DatabaseInsertNode{})
	r.Register(&CacheGetNode{})
	r.Register(&CacheSetNode{})

	// Utility nodes
	r.Register(&JSONParseNode{})
	r.Register(&JSONStringifyNode{})
	r.Register(&Base64EncodeNode{})
	r.Register(&Base64DecodeNode{})

	// AI nodes
	r.Register(&OpenAINode{})
	r.Register(&ClaudeNode{})
}

// Cache interface for node registry
type Cache interface {
	Get(ctx context.Context, key string) (interface{}, error)
	Set(ctx context.Context, key string, value interface{}, ttl int) error
}

// MetricsCollector collects execution metrics
type MetricsCollector struct {
	mu      sync.RWMutex
	metrics map[string]*WorkflowMetrics
}

// WorkflowMetrics holds metrics for a workflow
type WorkflowMetrics struct {
	TotalExecutions      uint64
	SuccessfulExecutions uint64
	FailedExecutions     uint64
	TotalDuration        time.Duration
	AvgDuration          time.Duration
	P50Duration          time.Duration
	P95Duration          time.Duration
	P99Duration          time.Duration
	LastExecution        time.Time
}

// ExecutionResult holds the result of a workflow execution
type ExecutionResult struct {
	Success  bool
	Duration time.Duration
	Output   map[string]interface{}
	Error    error
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		metrics: make(map[string]*WorkflowMetrics),
	}
}

// RecordExecution records workflow execution
func (m *MetricsCollector) RecordExecution(workflowID string, result *ExecutionResult) {
	m.mu.Lock()
	defer m.mu.Unlock()

	metrics, exists := m.metrics[workflowID]
	if !exists {
		metrics = &WorkflowMetrics{}
		m.metrics[workflowID] = metrics
	}

	metrics.TotalExecutions++
	if result.Success {
		metrics.SuccessfulExecutions++
	} else {
		metrics.FailedExecutions++
	}

	metrics.TotalDuration += result.Duration
	metrics.AvgDuration = metrics.TotalDuration / time.Duration(metrics.TotalExecutions)
	metrics.LastExecution = time.Now()
}

// GetMetrics returns all metrics
func (m *MetricsCollector) GetMetrics() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]interface{})
	for workflowID, metrics := range m.metrics {
		result[workflowID] = map[string]interface{}{
			"total_executions":     metrics.TotalExecutions,
			"successful_executions": metrics.SuccessfulExecutions,
			"failed_executions":    metrics.FailedExecutions,
			"avg_duration_ms":      metrics.AvgDuration.Milliseconds(),
			"last_execution":       metrics.LastExecution,
		}
	}

	return result
}
