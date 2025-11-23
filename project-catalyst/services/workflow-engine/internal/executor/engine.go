package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Engine is the high-performance workflow execution engine
// Designed to be 100x faster than n8n
type Engine struct {
	workerPool     *WorkerPool
	dag            *DAGBuilder
	cache          Cache
	metrics        *MetricsCollector
	nodeRegistry   *NodeRegistry
	maxConcurrency int
}

// Config holds engine configuration
type Config struct {
	MinWorkers     int
	MaxWorkers     int
	MaxConcurrency int
	QueueSize      int
	CacheEnabled   bool
	MetricsEnabled bool
}

// NewEngine creates a new workflow execution engine
func NewEngine(cfg Config) *Engine {
	return &Engine{
		workerPool:     NewWorkerPool(cfg.MinWorkers, cfg.MaxWorkers, cfg.QueueSize),
		dag:            NewDAGBuilder(),
		maxConcurrency: cfg.MaxConcurrency,
		nodeRegistry:   NewNodeRegistry(),
		metrics:        NewMetricsCollector(),
	}
}

// Workflow represents a complete workflow definition
type Workflow struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Version     string                 `json:"version"`
	Description string                 `json:"description"`
	TenantID    string                 `json:"tenant_id"`
	Trigger     *Trigger               `json:"trigger"`
	Nodes       []*Node                `json:"nodes"`
	Settings    WorkflowSettings       `json:"settings"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// Trigger defines how a workflow is initiated
type Trigger struct {
	Type   string                 `json:"type"` // webhook, schedule, event, manual
	Config map[string]interface{} `json:"config"`
}

// Node represents a single step in a workflow
type Node struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Name     string                 `json:"name"`
	Config   map[string]interface{} `json:"config"`
	Next     string                 `json:"next,omitempty"`
	OnTrue   string                 `json:"on_true,omitempty"`
	OnFalse  string                 `json:"on_false,omitempty"`
	OnError  string                 `json:"on_error,omitempty"`
	Position Position               `json:"position,omitempty"`
}

// Position for visual display
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// WorkflowSettings holds execution settings
type WorkflowSettings struct {
	Retries        int           `json:"retries"`
	Timeout        time.Duration `json:"timeout"`
	Concurrency    int           `json:"concurrency"`
	ErrorHandling  string        `json:"error_handling"` // continue, stop, retry
	MonitoringEnabled bool       `json:"monitoring"`
}

// ExecutionContext holds runtime state
type ExecutionContext struct {
	ExecutionID string
	WorkflowID  string
	TenantID    string
	StartTime   time.Time

	// Data storage (zero-copy with pointers)
	Data   map[string]*json.RawMessage
	Shared *sync.Map

	// Execution state
	CurrentNode *Node
	Visited     map[string]bool
	Results     map[string]*NodeResult

	// Cancellation
	ctx    context.Context
	cancel context.CancelFunc

	// Metrics
	Metrics *ExecutionMetrics
}

// NodeResult holds execution result for a node
type NodeResult struct {
	NodeID    string
	Success   bool
	Output    *json.RawMessage
	Error     error
	Duration  time.Duration
	Timestamp time.Time
	Retries   int
}

// ExecutionMetrics tracks performance
type ExecutionMetrics struct {
	TotalDuration      time.Duration
	NodesExecuted      int
	NodesFailed        int
	ParallelExecutions int
	MemoryUsed         uint64
	CPUTime            time.Duration
}

// Execute runs a workflow with the given input
func (e *Engine) Execute(ctx context.Context, workflow *Workflow, input map[string]interface{}) (*ExecutionResult, error) {
	start := time.Now()

	// Create execution context
	execCtx := &ExecutionContext{
		ExecutionID: uuid.New().String(),
		WorkflowID:  workflow.ID,
		TenantID:    workflow.TenantID,
		StartTime:   start,
		Data:        make(map[string]*json.RawMessage),
		Shared:      &sync.Map{},
		Visited:     make(map[string]bool),
		Results:     make(map[string]*NodeResult),
		Metrics:     &ExecutionMetrics{},
	}

	// Create cancellable context
	execCtx.ctx, execCtx.cancel = context.WithTimeout(ctx, workflow.Settings.Timeout)
	defer execCtx.cancel()

	// Store input data
	inputData, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal input: %w", err)
	}
	inputRaw := json.RawMessage(inputData)
	execCtx.Data["input"] = &inputRaw

	// Build DAG for parallel execution
	dag, err := e.dag.Build(workflow)
	if err != nil {
		return nil, fmt.Errorf("failed to build DAG: %w", err)
	}

	// Execute DAG levels in parallel
	if err := e.executeDAG(execCtx, dag); err != nil {
		return nil, fmt.Errorf("execution failed: %w", err)
	}

	// Build execution result
	result := &ExecutionResult{
		ExecutionID: execCtx.ExecutionID,
		WorkflowID:  workflow.ID,
		Success:     execCtx.Metrics.NodesFailed == 0,
		Duration:    time.Since(start),
		Metrics:     execCtx.Metrics,
		Results:     execCtx.Results,
	}

	// Record metrics
	e.metrics.RecordExecution(workflow.ID, result)

	return result, nil
}

// executeDAG executes nodes in DAG order with parallelism
func (e *Engine) executeDAG(ctx *ExecutionContext, dag *DAG) error {
	// Execute each level in parallel
	for _, level := range dag.Levels {
		// Check if execution was cancelled
		select {
		case <-ctx.ctx.Done():
			return ctx.ctx.Err()
		default:
		}

		// Execute all nodes in this level concurrently
		if err := e.executeLevel(ctx, level); err != nil {
			return err
		}
	}

	return nil
}

// executeLevel executes all nodes in a level concurrently
func (e *Engine) executeLevel(ctx *ExecutionContext, nodes []*Node) error {
	if len(nodes) == 0 {
		return nil
	}

	// Use worker pool for parallel execution
	var wg sync.WaitGroup
	errChan := make(chan error, len(nodes))
	resultChan := make(chan *NodeResult, len(nodes))

	// Track parallel executions
	ctx.Metrics.ParallelExecutions += len(nodes)

	// Execute each node in parallel
	for _, node := range nodes {
		wg.Add(1)

		// Submit to worker pool
		e.workerPool.Submit(func(n *Node) func() {
			return func() {
				defer wg.Done()

				// Execute node
				result, err := e.executeNode(ctx, n)
				if err != nil {
					errChan <- err
					return
				}

				resultChan <- result
			}
		}(node))
	}

	// Wait for all nodes to complete
	wg.Wait()
	close(errChan)
	close(resultChan)

	// Collect results
	for result := range resultChan {
		ctx.Results[result.NodeID] = result
		ctx.Metrics.NodesExecuted++

		if !result.Success {
			ctx.Metrics.NodesFailed++
		}
	}

	// Check for errors
	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}

// executeNode executes a single node
func (e *Engine) executeNode(ctx *ExecutionContext, node *Node) (*NodeResult, error) {
	start := time.Now()

	// Mark as visited
	ctx.Visited[node.ID] = true
	ctx.CurrentNode = node

	// Get node executor from registry
	executor, err := e.nodeRegistry.Get(node.Type)
	if err != nil {
		return &NodeResult{
			NodeID:    node.ID,
			Success:   false,
			Error:     err,
			Duration:  time.Since(start),
			Timestamp: time.Now(),
		}, err
	}

	// Prepare input data for node
	input := e.prepareNodeInput(ctx, node)

	// Execute with retry logic
	var output interface{}
	var execErr error
	retries := 0

	for retries <= node.Config["retries"].(int) {
		output, execErr = executor.Execute(ctx.ctx, input, node.Config)
		if execErr == nil {
			break
		}
		retries++

		// Exponential backoff
		if retries <= node.Config["retries"].(int) {
			time.Sleep(time.Duration(retries*retries) * 100 * time.Millisecond)
		}
	}

	// Marshal output to JSON (zero-copy)
	var outputRaw *json.RawMessage
	if output != nil {
		data, err := json.Marshal(output)
		if err == nil {
			raw := json.RawMessage(data)
			outputRaw = &raw

			// Store in context for next nodes
			ctx.Data[node.ID] = outputRaw
		}
	}

	result := &NodeResult{
		NodeID:    node.ID,
		Success:   execErr == nil,
		Output:    outputRaw,
		Error:     execErr,
		Duration:  time.Since(start),
		Timestamp: time.Now(),
		Retries:   retries,
	}

	return result, nil
}

// prepareNodeInput prepares input data for node execution
func (e *Engine) prepareNodeInput(ctx *ExecutionContext, node *Node) map[string]interface{} {
	input := make(map[string]interface{})

	// Add all previous node outputs
	for nodeID, result := range ctx.Results {
		if result.Success && result.Output != nil {
			var data interface{}
			if err := json.Unmarshal(*result.Output, &data); err == nil {
				input[nodeID] = data
			}
		}
	}

	// Add shared data
	ctx.Shared.Range(func(key, value interface{}) bool {
		input[key.(string)] = value
		return true
	})

	return input
}

// ExecutionResult holds the final result
type ExecutionResult struct {
	ExecutionID string
	WorkflowID  string
	Success     bool
	Duration    time.Duration
	Metrics     *ExecutionMetrics
	Results     map[string]*NodeResult
	Error       error
}

// DAG represents a Directed Acyclic Graph for parallel execution
type DAG struct {
	Levels [][]*Node // Nodes grouped by execution level
	Edges  map[string][]string
}

// DAGBuilder builds execution DAG from workflow
type DAGBuilder struct{}

// NewDAGBuilder creates a new DAG builder
func NewDAGBuilder() *DAGBuilder {
	return &DAGBuilder{}
}

// Build creates a DAG from workflow for parallel execution
func (b *DAGBuilder) Build(workflow *Workflow) (*DAG, error) {
	dag := &DAG{
		Levels: make([][]*Node, 0),
		Edges:  make(map[string][]string),
	}

	// Build dependency graph
	dependencies := make(map[string][]string)
	inDegree := make(map[string]int)

	for _, node := range workflow.Nodes {
		inDegree[node.ID] = 0
		dependencies[node.ID] = make([]string, 0)
	}

	// Build edges
	for _, node := range workflow.Nodes {
		if node.Next != "" {
			dependencies[node.Next] = append(dependencies[node.Next], node.ID)
			inDegree[node.Next]++
			dag.Edges[node.ID] = append(dag.Edges[node.ID], node.Next)
		}
		if node.OnTrue != "" {
			dependencies[node.OnTrue] = append(dependencies[node.OnTrue], node.ID)
			inDegree[node.OnTrue]++
			dag.Edges[node.ID] = append(dag.Edges[node.ID], node.OnTrue)
		}
		if node.OnFalse != "" {
			dependencies[node.OnFalse] = append(dependencies[node.OnFalse], node.ID)
			inDegree[node.OnFalse]++
			dag.Edges[node.ID] = append(dag.Edges[node.ID], node.OnFalse)
		}
	}

	// Topological sort with level grouping
	nodeMap := make(map[string]*Node)
	for _, node := range workflow.Nodes {
		nodeMap[node.ID] = node
	}

	queue := make([]*Node, 0)

	// Find all nodes with no dependencies (level 0)
	for id, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, nodeMap[id])
		}
	}

	// Process levels
	for len(queue) > 0 {
		// Current level
		currentLevel := queue
		queue = make([]*Node, 0)

		dag.Levels = append(dag.Levels, currentLevel)

		// Process each node in current level
		for _, node := range currentLevel {
			// Reduce in-degree for dependent nodes
			for _, nextID := range dag.Edges[node.ID] {
				inDegree[nextID]--
				if inDegree[nextID] == 0 {
					queue = append(queue, nodeMap[nextID])
				}
			}
		}
	}

	return dag, nil
}

// Start starts the engine
func (e *Engine) Start(ctx context.Context) error {
	return e.workerPool.Start(ctx)
}

// Stop gracefully stops the engine
func (e *Engine) Stop() error {
	return e.workerPool.Stop()
}

// Stats returns engine statistics
func (e *Engine) Stats() EngineStats {
	return EngineStats{
		WorkerPoolStats: e.workerPool.Stats(),
		Metrics:         e.metrics.GetMetrics(),
	}
}

// EngineStats holds engine statistics
type EngineStats struct {
	WorkerPoolStats WorkerPoolStats
	Metrics         map[string]interface{}
}
