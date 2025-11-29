package sce

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/vas/smsc/internal/messaging"
)

// FlowNodeType enumerates supported SCE operations.
type FlowNodeType string

const (
	NodeSendSMS   FlowNodeType = "send_sms"
	NodeWaitInput FlowNodeType = "wait_input"
	NodeInvokeURL FlowNodeType = "invoke_url"
	NodeRoute     FlowNodeType = "route"
)

// FlowNode describes a single action in the service graph.
type FlowNode struct {
	ID         string                 `json:"id"`
	Type       FlowNodeType           `json:"type"`
	Next       string                 `json:"next"`
	Parameters map[string]interface{} `json:"parameters"`
	Branches   map[string]string      `json:"branches"`
}

// Flow aggregates FlowNodes into executable pipelines.
type Flow struct {
	ID     string              `json:"id"`
	Name   string              `json:"name"`
	Tenant string              `json:"tenant"`
	Start  string              `json:"start"`
	Nodes  map[string]FlowNode `json:"nodes"`
}

// Engine executes registered flows for MO/USSD sessions.
type Engine struct {
	mu    sync.RWMutex
	flows map[string]Flow
}

// NewEngine constructs an Engine.
func NewEngine() *Engine {
	return &Engine{flows: make(map[string]Flow)}
}

// RegisterFlow loads a flow definition from JSON.
func (e *Engine) RegisterFlow(data []byte) (Flow, error) {
	var flow Flow
	if err := json.Unmarshal(data, &flow); err != nil {
		return Flow{}, fmt.Errorf("sce: parse flow: %w", err)
	}
	if flow.Start == "" {
		return Flow{}, errors.New("sce: start node is required")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.flows[flow.ID] = flow
	return flow, nil
}

// Execute runs the flow for a given message and returns the next action.
func (e *Engine) Execute(ctx context.Context, flowID string, msg messaging.Message, input string) (messaging.Message, error) {
	e.mu.RLock()
	flow, ok := e.flows[flowID]
	e.mu.RUnlock()
	if !ok {
		return msg, fmt.Errorf("sce: flow %s not found", flowID)
	}

	current := flow.Start
	for {
		select {
		case <-ctx.Done():
			return msg, ctx.Err()
		default:
		}

		node, ok := flow.Nodes[current]
		if !ok {
			return msg, fmt.Errorf("sce: node %s missing", current)
		}

		switch node.Type {
		case NodeSendSMS:
			text := fmt.Sprintf("%v", node.Parameters["text"])
			msg.Text = strings.ReplaceAll(text, "{{input}}", input)
		case NodeWaitInput:
			// Input is handled by the USSD gateway; return awaiting state.
			return msg, nil
		case NodeInvokeURL:
			// For brevity we simulate invocation with metadata injection.
			url := fmt.Sprintf("%v", node.Parameters["url"])
			if msg.Metadata == nil {
				msg.Metadata = make(map[string]string)
			}
			msg.Metadata["invoke_url"] = url
		case NodeRoute:
			// Branch based on provided input.
			branch := node.Branches[strings.ToLower(input)]
			if branch == "" {
				branch = node.Branches["default"]
			}
			if branch == "" {
				return msg, fmt.Errorf("sce: no branch match for input %s", input)
			}
			current = branch
			continue
		default:
			return msg, fmt.Errorf("sce: unsupported node type %s", node.Type)
		}

		if node.Next == "" {
			return msg, nil
		}
		current = node.Next
	}
}
