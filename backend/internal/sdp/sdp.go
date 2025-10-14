package sdp

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/example/smsc/internal/core"
)

// WorkflowStep describes a stage of service delivery.
type WorkflowStep struct {
	Name        string
	Description string
	Timeout     time.Duration
}

// Workflow is a collection of steps executed sequentially.
type Workflow struct {
	ID        string
	TenantID  string
	Steps     []WorkflowStep
	CreatedAt time.Time
}

// Orchestrator manages workflows feeding into the SMSC pipeline.
type Orchestrator struct {
	mu        sync.RWMutex
	workflows map[string]Workflow
}

func NewOrchestrator() *Orchestrator {
	return &Orchestrator{workflows: make(map[string]Workflow)}
}

// RegisterWorkflow stores a workflow definition.
func (o *Orchestrator) RegisterWorkflow(wf Workflow) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.workflows[wf.ID] = wf
}

// Execute adds workflow context to message metadata.
func (o *Orchestrator) Execute(ctx context.Context, workflowID string, msg *core.Message) (*core.Message, error) {
	o.mu.RLock()
	wf, ok := o.workflows[workflowID]
	o.mu.RUnlock()
	if !ok {
		return nil, errors.New("workflow not found")
	}
	if msg.Metadata == nil {
		msg.Metadata = make(map[string]string)
	}
	msg.Metadata["workflow"] = wf.ID
	msg.Metadata["steps"] = string(rune(len(wf.Steps)))
	return msg, nil
}

// List returns registered workflows.
func (o *Orchestrator) List() []Workflow {
	o.mu.RLock()
	defer o.mu.RUnlock()
	list := make([]Workflow, 0, len(o.workflows))
	for _, wf := range o.workflows {
		list = append(list, wf)
	}
	return list
}
