package smpp

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"github.com/vas/smsc/internal/firewall"
	"github.com/vas/smsc/internal/messaging"
	"github.com/vas/smsc/internal/storage"
)

// Server implements a simplified SMPP 3.4 style listener suitable for testing.
type Server struct {
	addr     string
	broker   *messaging.Broker
	firewall *firewall.Engine
	store    storage.Repository
}

// New creates a new SMPP server instance.
func New(addr string, broker *messaging.Broker, firewall *firewall.Engine, store storage.Repository) *Server {
	return &Server{addr: addr, broker: broker, firewall: firewall, store: store}
}

// Start begins listening for SMPP clients.
func (s *Server) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	log.Printf("smpp listening on %s", s.addr)
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("smpp accept error: %v", err)
			continue
		}
		go s.handleConnection(ctx, conn)
	}
}

func (s *Server) handleConnection(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	remote := conn.RemoteAddr().(*net.TCPAddr)
	if action := s.firewall.EvaluateIP(remote.IP.String()); action == firewall.ActionBlock {
		_ = conn.Close()
		return
	}

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, "|")
		if len(parts) < 3 {
			fmt.Fprintf(conn, "ERR|INVALID|%s\n", time.Now().Format(time.RFC3339))
			continue
		}
		tenantID, destination, text := parts[0], parts[1], parts[2]
		msg := messaging.Message{
			ID:        fmt.Sprintf("smpp-%d", time.Now().UnixNano()),
			TenantID:  tenantID,
			From:      "SMPP",
			To:        destination,
			Text:      text,
			Protocol:  "SMPP",
			Direction: messaging.DirectionMT,
			Status:    messaging.StatusQueued,
			Metadata:  map[string]string{"source_conn": remote.IP.String()},
			CreatedAt: time.Now(),
		}

		decision := s.firewall.Evaluate(ctx, msg)
		if decision.Action == firewall.ActionBlock {
			fmt.Fprintf(conn, "ERR|BLOCKED|%s\n", decision.RuleID)
			continue
		}

		if err := s.store.StoreMessage(ctx, msg); err != nil {
			log.Printf("smpp store error: %v", err)
		}

		if err := s.broker.Enqueue(ctx, msg); err != nil {
			fmt.Fprintf(conn, "ERR|BUSY|%s\n", err.Error())
			continue
		}

		fmt.Fprintf(conn, "ACK|%s|%s\n", msg.ID, time.Now().Format(time.RFC3339))
	}

	if err := scanner.Err(); err != nil {
		log.Printf("smpp connection error: %v", err)
	}
}
