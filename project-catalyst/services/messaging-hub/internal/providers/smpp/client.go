package smpp

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/linxGnu/gosmpp"
	"github.com/linxGnu/gosmpp/data"
	"github.com/linxGnu/gosmpp/pdu"
)

type Config struct {
	ID       string
	Addr     string
	User     string
	Password string
	SystemType string
	SourceAddr string
}

type Provider struct {
	id          string
	session     *gosmpp.Session
	transceiver *gosmpp.Transceiver
	cfg         Config
	logger      *slog.Logger
	status      string
	mu          sync.RWMutex
}

func New(logger *slog.Logger, cfg Config) (*Provider, error) {
	auth := gosmpp.Auth{
		SMSC:       cfg.Addr,
		SystemID:   cfg.User,
		Password:   cfg.Password,
		SystemType: cfg.SystemType,
	}

	// Create Session using modern API (Session replaces TransceiverSession)
	// TRXConnector(dialer, auth)
	connector := gosmpp.TRXConnector(gosmpp.NonTLSDialer, auth)
	
	settings := gosmpp.Settings{
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	session, err := gosmpp.NewSession(
		connector,
		settings,
		5*time.Second,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	p := &Provider{
		id:          cfg.ID,
		session:     session,
		cfg:         cfg,
		logger:      logger,
		status:      "connected",
	}

	return p, nil
}

func (p *Provider) ID() string {
	return p.id
}

func (p *Provider) Status() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.status
}

func (p *Provider) Type() string {
	return "smpp"
}

func (p *Provider) Send(ctx context.Context, to, text, senderID string) (string, error) {
	// Defaults if not provided
	srcAddr := p.cfg.SourceAddr
	if senderID != "" {
		srcAddr = senderID
	}

	// Prepare SubmitSM PDU
	packet := pdu.NewSubmitSM()
	submitSM, ok := packet.(*pdu.SubmitSM)
	if !ok {
		return "", fmt.Errorf("failed to cast PDU to SubmitSM")
	}
	
	// Source Address (Sender ID)
	// Use byte casting for constants if named ones are missing
	// TON: Alphanumeric = 5
	submitSM.SourceAddr.SetTon(byte(5)) 
	// NPI: Unknown = 0
	submitSM.SourceAddr.SetNpi(byte(0))
	_ = submitSM.SourceAddr.SetAddress(srcAddr)

	// Dest Address (Recipient)
	// TON: International = 1
	submitSM.DestAddr.SetTon(byte(1))
	// NPI: ISDN = 1
	submitSM.DestAddr.SetNpi(byte(1))
	_ = submitSM.DestAddr.SetAddress(to)

	// Message Content 
	// Use data.GSM7BIT
	if err := submitSM.Message.SetMessageWithEncoding(text, data.GSM7BIT); err != nil {
		// Fallback ignored if undefined
	}

	// Send PDU
	// Session has Transceiver() which has Submit(). Returns only error (async).
	err := p.session.Transceiver().Submit(submitSM)
	if err != nil {
		return "", fmt.Errorf("smpp submit failed: %w", err)
	}

	// Can't return MessageID in async mode easily without a tracker/future.
	// Returning empty ID.
	return "", nil 
}

func (p *Provider) Close() error {
	if p.session != nil {
		return p.session.Close()
	}
	return nil
}
