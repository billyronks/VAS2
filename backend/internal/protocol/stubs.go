package protocol

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"strconv"
	"time"

	"github.com/example/smsc/internal/core"
)

// SMPPConnector is a placeholder illustrating SMPP integration points.
type SMPPConnector struct {
	name   string
	addr   string
	cancel context.CancelFunc
}

func NewSMPPConnector(name, addr string) *SMPPConnector {
	return &SMPPConnector{name: name, addr: addr}
}

func (s *SMPPConnector) Name() string { return s.name }

func (s *SMPPConnector) Start(ctx context.Context, queue chan<- *core.Message) error {
	ctx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case t := <-ticker.C:
				msg := &core.Message{
					ID:          "smpp-heartbeat",
					TenantID:    "internal",
					Protocol:    core.ProtocolSMPP,
					Source:      "smpp",
					Destination: "monitor",
					Payload:     []byte("heartbeat"),
					SubmitTime:  t,
					Metadata:    map[string]string{"type": "heartbeat"},
				}
				select {
				case queue <- msg:
				default:
					log.Printf("smpp connector queue full")
				}
			}
		}
	}()
	log.Printf("SMPP connector %s listening on %s", s.name, s.addr)
	return nil
}

func (s *SMPPConnector) Stop() error {
	if s.cancel != nil {
		s.cancel()
		return nil
	}
	return errors.New("smpp connector not started")
}

// SIGTRANConnector stub.
type SIGTRANConnector struct {
	name string
}

func NewSIGTRANConnector(name string) *SIGTRANConnector { return &SIGTRANConnector{name: name} }

func (s *SIGTRANConnector) Name() string { return s.name }

func (s *SIGTRANConnector) Start(ctx context.Context, queue chan<- *core.Message) error {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case t := <-ticker.C:
				queue <- &core.Message{
					ID:          "sigtran-link-test",
					TenantID:    "voice-core",
					Protocol:    core.ProtocolSIGTRAN,
					Source:      "stp",
					Destination: "sigtran-monitor",
					Payload:     []byte("link-test"),
					SubmitTime:  t,
				}
			}
		}
	}()
	log.Printf("SIGTRAN connector %s initialized", s.name)
	return nil
}

func (s *SIGTRANConnector) Stop() error { return nil }

// XMPPConnector represents carrier-grade chat ingestion (e.g. MongooseIM).
type XMPPConnector struct {
	name string
}

func NewXMPPConnector(name string) *XMPPConnector { return &XMPPConnector{name: name} }

func (x *XMPPConnector) Name() string { return x.name }

func (x *XMPPConnector) Start(ctx context.Context, queue chan<- *core.Message) error {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case t := <-ticker.C:
				queue <- &core.Message{
					ID:          "xmpp-ping",
					TenantID:    "ucaas-core",
					Protocol:    core.ProtocolXMPP,
					Source:      "mongooseim",
					Destination: "presence-service",
					Payload:     []byte("ping"),
					SubmitTime:  t,
					Metadata: map[string]string{
						"cluster": "primary",
					},
				}
			}
		}
	}()
	log.Printf("XMPP connector %s streaming events", x.name)
	return nil
}

func (x *XMPPConnector) Stop() error { return nil }

// OTTConnector simulates OTT/social channel webhooks (WhatsApp, Instagram, Telegram, etc.).
type OTTConnector struct {
	name     string
	protocol core.MessageProtocol
}

func NewOTTConnector(name string, protocol core.MessageProtocol) *OTTConnector {
	return &OTTConnector{name: name, protocol: protocol}
}

func (o *OTTConnector) Name() string { return o.name }

func (o *OTTConnector) Start(ctx context.Context, queue chan<- *core.Message) error {
	go func() {
		ticker := time.NewTicker(7 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case t := <-ticker.C:
				queue <- &core.Message{
					ID:          o.protocol.String() + "-event",
					TenantID:    "ott-suite",
					Protocol:    o.protocol,
					Source:      string(o.protocol),
					Destination: "campaign-orchestrator",
					Payload:     []byte("notification"),
					SubmitTime:  t,
					Metadata: map[string]string{
						"fallback": "enabled",
					},
				}
			}
		}
	}()
	log.Printf("OTT connector %s streaming %s", o.name, o.protocol)
	return nil
}

func (o *OTTConnector) Stop() error { return nil }

// VoiceCDRConnector represents ingestion of wholesale voice CDR batches.
type VoiceCDRConnector struct {
	name string
}

func NewVoiceCDRConnector(name string) *VoiceCDRConnector { return &VoiceCDRConnector{name: name} }

func (v *VoiceCDRConnector) Name() string { return v.name }

func (v *VoiceCDRConnector) Start(ctx context.Context, queue chan<- *core.Message) error {
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case t := <-ticker.C:
				cdrCount := 100000 + rand.Intn(1000)
				queue <- &core.Message{
					ID:          "voice-cdr-batch",
					TenantID:    "inVoice",
					Protocol:    core.ProtocolVoiceCDR,
					Source:      "billing-node",
					Destination: "revenue-assurance",
					Payload:     []byte("cdr-batch"),
					SubmitTime:  t,
					Metadata: map[string]string{
						"records":        strconv.Itoa(cdrCount),
						"geo_redundancy": "active",
					},
				}
			}
		}
	}()
	log.Printf("Voice CDR connector %s streaming batches", v.name)
	return nil
}

func (v *VoiceCDRConnector) Stop() error { return nil }
