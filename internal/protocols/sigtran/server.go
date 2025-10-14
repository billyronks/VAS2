package sigtran

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/vas/smsc/internal/firewall"
	"github.com/vas/smsc/internal/messaging"
	"github.com/vas/smsc/internal/storage"
)

// Server is a lightweight SIGTRAN/M3UA façade that listens on UDP to simulate SCTP.
type Server struct {
	addr     string
	broker   *messaging.Broker
	firewall *firewall.Engine
	store    storage.Repository
}

// New constructs a Server bound to the given address.
func New(addr string, broker *messaging.Broker, firewall *firewall.Engine, store storage.Repository) *Server {
	return &Server{addr: addr, broker: broker, firewall: firewall, store: store}
}

// Start opens a UDP listener and decodes simplified signalling payloads.
func (s *Server) Start(ctx context.Context) error {
	udpAddr, err := net.ResolveUDPAddr("udp", s.addr)
	if err != nil {
		return err
	}
	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		return err
	}
	defer conn.Close()
	log.Printf("sigtran (udp facade) listening on %s", s.addr)

	buf := make([]byte, 2048)
	for {
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				if ctx.Err() != nil {
					return nil
				}
				continue
			}
			return err
		}

		if action := s.firewall.EvaluateIP(remote.IP.String()); action == firewall.ActionBlock {
			continue
		}

		payload := string(buf[:n])
		msg := messaging.Message{
			ID:        fmt.Sprintf("sigtran-%d", time.Now().UnixNano()),
			TenantID:  "core-network",
			From:      remote.IP.String(),
			To:        "msc",
			Text:      payload,
			Protocol:  "SIGTRAN",
			Direction: messaging.DirectionMO,
			Status:    messaging.StatusQueued,
			Metadata:  map[string]string{"opc": remote.IP.String()},
			CreatedAt: time.Now(),
		}

		decision := s.firewall.Evaluate(ctx, msg)
		if decision.Action == firewall.ActionBlock {
			continue
		}

		if err := s.store.StoreMessage(ctx, msg); err != nil {
			log.Printf("sigtran store error: %v", err)
		}

		if err := s.broker.Enqueue(ctx, msg); err != nil {
			log.Printf("sigtran queue error: %v", err)
		}
	}
}
