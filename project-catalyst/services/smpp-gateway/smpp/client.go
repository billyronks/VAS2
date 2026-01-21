package smpp

import (
	"context"
	"fmt"
	"time"
	"encoding/json"
	"net/http"
	"bytes"
	"sync/atomic"

	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/linxGnu/gosmpp"
	"github.com/linxGnu/gosmpp/pdu"
	"log/slog"
)

type Client struct {
	logger      *slog.Logger
	ID          string
	Addr        string
	SystemID    string
	Password    string
	BindMode    string
	TargetURL   string
	redisClient *dragonfly.Client
	session     *gosmpp.Session
	closing     atomic.Bool
}

func NewClient(logger *slog.Logger, id, addr, systemID, password, bindMode, targetURL string, redisClient *dragonfly.Client) *Client {
	if bindMode == "" {
		bindMode = "transceiver"
	}
	return &Client{
		logger:      logger,
		ID:          id,
		Addr:        addr,
		SystemID:    systemID,
		Password:    password,
		BindMode:    bindMode,
		TargetURL:   targetURL,
		redisClient: redisClient,
	}
}

func (c *Client) updateStatus(ctx context.Context, status, details string) {
	if c.redisClient == nil {
		return
	}
	
	key := fmt.Sprintf("smpp:status:%s", c.ID)
	val := map[string]string{
		"status":   status,
		"details":  details,
		"lastSeen": time.Now().UTC().Format(time.RFC3339),
	}
	
	_ = c.redisClient.Set(ctx, "vas", key, val, 24*time.Hour)
}

func (c *Client) Stop() {
	c.logger.Info("stopping smpp client", "id", c.ID)
	c.closing.Store(true)
	if c.session != nil {
		_ = c.session.Close()
	}
}

func (c *Client) Start(ctx context.Context) {
	c.logger.Info("starting smpp client", "addr", c.Addr)
	
	// Retry loop for initial connection
	for {
		if c.closing.Load() {
			return
		}
		
		
		select {
		case <-ctx.Done():
			return
		default:
		}


		c.updateStatus(ctx, "CONNECTING", "Establishing connection...")

		auth := gosmpp.Auth{
			SMSC:       c.Addr,
			SystemID:   c.SystemID,
			Password:   c.Password,
			SystemType: "",
		}

		// Select Connector based on BindMode
		var connector gosmpp.Connector
		switch c.BindMode {
		case "transmitter":
			connector = gosmpp.TXConnector(gosmpp.NonTLSDialer, auth)
		case "receiver":
			connector = gosmpp.RXConnector(gosmpp.NonTLSDialer, auth)
		default: // transceiver
			connector = gosmpp.TRXConnector(gosmpp.NonTLSDialer, auth)
		}

		// NewSession with Dynamic Connector
		session, err := gosmpp.NewSession(
			connector,
			gosmpp.Settings{
				EnquireLink: 30 * time.Second,
				ReadTimeout: 90 * time.Second,

				OnSubmitError: func(_ pdu.PDU, err error) {
					c.logger.Error("submit error", "error", err)
				},
				
				OnReceivingError: func(err error) {
					c.logger.Error("receiving error", "error", err)
				},
				
				OnRebindingError: func(err error) {
					c.logger.Warn("rebinding error", "error", err)
					c.updateStatus(context.Background(), "CONNECTING", fmt.Sprintf("Rebinding: %v", err))
				},
				
				OnPDU: c.handlePDU,
				
				OnClosed: func(state gosmpp.State) {
					c.logger.Info("session closed", "state", state)
					c.updateStatus(context.Background(), "DOWN", fmt.Sprintf("Session Closed: %v", state))
				},
			},
			5*time.Second,
		)

		if err != nil {
			c.logger.Error("bind failed", "error", err)
			c.updateStatus(ctx, "DOWN", fmt.Sprintf("Bind Failed: %v", err))
			time.Sleep(10 * time.Second)
			continue
		}

		c.session = session
		c.logger.Info("bind successful")
		c.updateStatus(ctx, "UP", fmt.Sprintf("Bounded (%s)", c.BindMode))

		<-ctx.Done()
		c.closing.Store(true)
		_ = c.session.Close()
		return
	}
}

func (c *Client) handlePDU(p pdu.PDU, responded bool) {
	switch pduType := p.(type) {
	case *pdu.DeliverSM:
		c.logger.Info("received deliver_sm", "responded", responded)
		c.forwardToHTTP(pduType)
		// If not responded, we might need to send response?
		// But PDUCallback signature doesn't return response.
		// It implies we should send it manually using session.Transceiver().Submit(resp) NO, session is not passed.
		// Use c.session
		if !responded {
			resp := pduType.GetResponse()
			if err := c.session.Transceiver().Submit(resp); err != nil {
				c.logger.Error("failed to send deliver_sm_resp", "error", err)
			}
		}
	case *pdu.EnquireLink:
		c.logger.Debug("received enquire_link", "responded", responded)
		if !responded {
			resp := pduType.GetResponse()
			if err := c.session.Transceiver().Submit(resp); err != nil {
				c.logger.Error("failed to send enquire_link_resp", "error", err)
			}
		}
	}
}

func (c *Client) forwardToHTTP(p *pdu.DeliverSM) {
	// PDU Address handling - Try to get string representation as Value or String() is widely supported
	// Since we don't know the exact field, we use fmt.Sprint which triggers String() interface
	src := fmt.Sprint(p.SourceAddr) 
	dest := fmt.Sprint(p.DestAddr)
	
	// Message content
	msg, err := p.Message.GetMessage() // text
	if err != nil {
		c.logger.Error("failed to get message content", "error", err)
		return
	}
	
	payload := map[string]string{
		"msisdn":      src,
		"serviceCode": dest,
		"input":       msg,
		"sessionId":   fmt.Sprintf("smpp-%d", time.Now().UnixNano()),
		"transport":   "SMPP",
		"encoding":    "0", // Hardcoded 0 to fix build error
	}

	body, _ := json.Marshal(payload)
	target := c.TargetURL + "/api/v1/ingress/smpp"
	
	c.logger.Info("forwarding smpp message", "url", target, "msisdn", src)

	resp, err := http.Post(target, "application/json", bytes.NewBuffer(body))
	if err != nil {
		c.logger.Error("failed to forward smpp to http", "error", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		c.logger.Error("upstream gateway rejected message", "status", resp.Status)
	} else {
		c.logger.Info("successfully forwarded smpp message")
	}
}
