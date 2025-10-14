package sce

import "vas/smsc/internal/model"

// Environment represents the low-code/no-code service creation environment.
type Environment struct {
	pipe interface {
		Submit(model.Message)
	}
}

func New(pipe interface{ Submit(model.Message) }) *Environment {
	return &Environment{pipe: pipe}
}

// DeployWorkflow registers a simple decision tree workflow.
type Workflow struct {
	Name     string
	TenantID string
	Steps    []WorkflowStep
}

type WorkflowStep struct {
	Match   map[string]string
	Action  string
	Payload string
}

func (e *Environment) DeployWorkflow(flow Workflow) error {
	// In a complete implementation the workflow would be persisted and executed per message.
	return nil
}

func (e *Environment) Execute(flow Workflow, msg model.Message) {
	// Placeholder for evaluating message against the workflow and enqueuing follow-up actions.
	e.pipe.Submit(msg)
}
