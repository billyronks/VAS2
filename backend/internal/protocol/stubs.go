package protocol

import (
	"context"
	"errors"
	"log"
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
		<-ctx.Done()
	}()
	log.Printf("SIGTRAN connector %s initialized", s.name)
	return nil
}

func (s *SIGTRANConnector) Stop() error { return nil }

// USSDGatewayConnector handles USSD sessions bridging to SMPP or HTTP.
type USSDGatewayConnector struct {
	name string
}

func NewUSSDGatewayConnector(name string) *USSDGatewayConnector {
	return &USSDGatewayConnector{name: name}
}

func (u *USSDGatewayConnector) Name() string { return u.name }

func (u *USSDGatewayConnector) Start(ctx context.Context, queue chan<- *core.Message) error {
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case t := <-ticker.C:
				queue <- &core.Message{
					ID:          "ussd-keepalive",
					TenantID:    "internal",
					Protocol:    core.ProtocolUSSD,
					Source:      "*123#",
					Destination: "ussd",
					Payload:     []byte("keepalive"),
					SubmitTime:  t,
					Metadata:    map[string]string{"type": "keepalive"},
				}
			}
		}
	}()
	log.Printf("USSD gateway %s online", u.name)
	return nil
}

func (u *USSDGatewayConnector) Stop() error { return nil }
