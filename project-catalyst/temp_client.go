package smpp

import (
	"context"
	"fmt"
	"log/slog"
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
	cfg         Config
	logger      *slog.Logger
}

func New(logger *slog.Logger, cfg Config) (*Provider, error) {
	auth := gosmpp.Auth{
		SMSC:       cfg.Addr,
		SystemID:   cfg.User,
		Password:   cfg.Password,
		SystemType: cfg.SystemType,
	}

	// Create Transceiver (TRX) for sending and receiving
	trans, err := gosmpp.NewTransceiverSession(gosmpp.NonBlockingConnector(auth, 5), gosmpp.Settings{
		ReadTimeout: 10 * time.Second,
	}, 5 * time.Second)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create transceiver: %w", err)
	}

	p := &Provider{
		id:          cfg.ID,
		session:     trans,
		cfg:         cfg,
		logger:      logger,
	}

	return p, nil
}

func (p *Provider) ID() string {
	return p.id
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
	submitSM := pdu.NewSubmitSM()
	
	// Source Address (Sender ID) - Direct Field Assignment
	submitSM.SourceAddr.Ton = data.TONAlphanumeric
	submitSM.SourceAddr.Npi = data.NPIUnknown
	submitSM.SourceAddr.Value = srcAddr

	// Dest Address (Recipient) - Direct Field Assignment
	submitSM.DestAddr.Ton = data.TONInternational
	submitSM.DestAddr.Npi = data.NPIISDN
	submitSM.DestAddr.Value = to

	// Message Content (GSM 7-bit default, handle UCS2 later if needed)
	if err := submitSM.Message.SetMessageWithEncoding(text, data.MCS_GSM7BIT); err != nil {
		// Fallback or error? Let's try raw bytes if encoding fails (ascii)
		submitSM.Message.SetMessageWithEncoding(text, data.MCS_Latin1)
	}

	// Send PDU
	resp, err := p.session.Submit(submitSM)
	if err != nil {
		return "", fmt.Errorf("smpp submit failed: %w", err)
	}

	// Helper to cast response to SubmitSMResp to get MessageID
	if respPDU, ok := resp.(*pdu.SubmitSMResp); ok {
		return respPDU.MessageID, nil
	}
	
	return "", nil // Should technically have an ID if successful
}

func (p *Provider) Close() error {
	if p.session != nil {
		return p.session.Close()
	}
	return nil
}
