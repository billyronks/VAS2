package routing

import (
	"context"
	"log"

	fw "github.com/vas/smsc/internal/firewall"
	"github.com/vas/smsc/internal/messaging"
	"github.com/vas/smsc/internal/sdp"
	"github.com/vas/smsc/internal/storage"
)

// DeliveryHandler is a default handler that enriches messages through the SDP
// orchestrator and updates persistence layers.
type DeliveryHandler struct {
	store        storage.Repository
	orchestrator *sdp.Orchestrator
	firewall     *fw.Engine
}

// NewDeliveryHandler constructs a DeliveryHandler instance.
func NewDeliveryHandler(store storage.Repository, orchestrator *sdp.Orchestrator, firewall *fw.Engine) *DeliveryHandler {
	return &DeliveryHandler{store: store, orchestrator: orchestrator, firewall: firewall}
}

// Name identifies the handler.
func (h *DeliveryHandler) Name() string { return "delivery" }

// Handle processes a message and simulates delivery to downstream gateways.
func (h *DeliveryHandler) Handle(ctx context.Context, msg messaging.Message) error {
	decision := h.firewall.Evaluate(ctx, msg)
	if decision.Action == fw.ActionBlock {
		log.Printf("delivery handler blocked message %s via rule %s", msg.ID, decision.RuleID)
		return h.store.UpdateMessageStatus(ctx, msg.ID, messaging.StatusFailed)
	}

	connector := msg.Metadata["connector"]
	if connector != "" && h.orchestrator != nil {
		enriched, err := h.orchestrator.Execute(ctx, connector, msg)
		if err != nil {
			log.Printf("connector %s failed: %v", connector, err)
			return err
		}
		msg = enriched
	}

	msg.Status = messaging.StatusDispatched
	if err := h.store.UpdateMessageStatus(ctx, msg.ID, msg.Status); err != nil {
		return err
	}

	return nil
}
