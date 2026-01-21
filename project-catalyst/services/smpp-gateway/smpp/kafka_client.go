package smpp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/linxGnu/gosmpp"
	"github.com/linxGnu/gosmpp/data"
	"github.com/linxGnu/gosmpp/pdu"
	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/project-catalyst/pkg/messaging"
	"github.com/project-catalyst/pkg/models"
	"github.com/segmentio/kafka-go"
)

// KafkaClient is an enhanced SMPP client that consumes from Kafka topics
// per PAiCore SMSC architecture
type KafkaClient struct {
	logger      *slog.Logger
	ID          string
	NetworkID   int
	Addr        string
	SystemID    string
	Password    string
	SystemType  string
	redisClient *dragonfly.Client
	session     *gosmpp.Session
	closing     atomic.Bool

	// Kafka
	kafkaBrokers []string
	consumer     *kafka.Reader
	cdrProducer  *messaging.Producer
	dlrProducer  *messaging.Producer
	retryProducer *messaging.Producer

	// Message tracking for DLRs
	pendingMsgs sync.Map // messageID -> MessageEvent

	// Config
	RequestDLR bool
	TPS        int
}

type KafkaClientConfig struct {
	ID           string
	NetworkID    int
	Addr         string
	SystemID     string
	Password     string
	SystemType   string
	KafkaBrokers []string
	RedisClient  *dragonfly.Client
	RequestDLR   bool
	TPS          int
}

func NewKafkaClient(logger *slog.Logger, cfg KafkaClientConfig) *KafkaClient {
	return &KafkaClient{
		logger:       logger,
		ID:           cfg.ID,
		NetworkID:    cfg.NetworkID,
		Addr:         cfg.Addr,
		SystemID:     cfg.SystemID,
		Password:     cfg.Password,
		SystemType:   cfg.SystemType,
		redisClient:  cfg.RedisClient,
		kafkaBrokers: cfg.KafkaBrokers,
		RequestDLR:   cfg.RequestDLR,
		TPS:          cfg.TPS,
	}
}

func (c *KafkaClient) Start(ctx context.Context) error {
	c.logger.Info("starting kafka smpp client", "network_id", c.NetworkID, "addr", c.Addr)

	// Initialize Kafka consumer for this network
	topic := fmt.Sprintf("%d%s", c.NetworkID, messaging.SMPPMessageTopicSuffix)
	groupID := messaging.SMPPMessageGroupIDPrefix + strconv.Itoa(c.NetworkID)
	
	c.consumer = kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.kafkaBrokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1,
		MaxBytes: 10e6,
	})

	// Initialize producers
	c.cdrProducer = messaging.NewProducer(c.kafkaBrokers, messaging.CDRTopic, "smpp-cdr-"+c.ID)
	c.dlrProducer = messaging.NewProducer(c.kafkaBrokers, messaging.PreDeliverTopic, "smpp-dlr-"+c.ID)
	c.retryProducer = messaging.NewProducer(c.kafkaBrokers, messaging.RetriesTopic, "smpp-retry-"+c.ID)

	// Connect to SMSC
	if err := c.connect(ctx); err != nil {
		return err
	}

	// Start message consumer
	go c.consumeMessages(ctx)

	return nil
}

func (c *KafkaClient) connect(ctx context.Context) error {
	c.updateStatus(ctx, "CONNECTING", "Establishing SMPP connection...")

	auth := gosmpp.Auth{
		SMSC:       c.Addr,
		SystemID:   c.SystemID,
		Password:   c.Password,
		SystemType: c.SystemType,
	}

	session, err := gosmpp.NewSession(
		gosmpp.TRXConnector(gosmpp.NonTLSDialer, auth),
		gosmpp.Settings{
			EnquireLink: 30 * time.Second,
			ReadTimeout: 90 * time.Second,
			WriteTimeout: 15 * time.Second,

			OnSubmitError: func(p pdu.PDU, err error) {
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
				c.updateStatus(context.Background(), "DOWN", fmt.Sprintf("Closed: %v", state))
			},
		},
		5*time.Second,
	)

	if err != nil {
		c.updateStatus(ctx, "DOWN", fmt.Sprintf("Bind failed: %v", err))
		return err
	}

	c.session = session
	c.updateStatus(ctx, "UP", "Bound (Transceiver)")
	c.logger.Info("smpp session established", "network_id", c.NetworkID)
	return nil
}

func (c *KafkaClient) consumeMessages(ctx context.Context) {
	c.logger.Info("starting kafka consumer", "topic", fmt.Sprintf("%d.smpp.sms", c.NetworkID))

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if c.closing.Load() {
			return
		}

		msg, err := c.consumer.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			c.logger.Error("failed to fetch kafka message", "error", err)
			time.Sleep(1 * time.Second)
			continue
		}

		var event models.MessageEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.logger.Error("failed to unmarshal message event", "error", err)
			c.consumer.CommitMessages(ctx, msg)
			continue
		}

		// Send via SMPP
		messageID, err := c.submitSM(ctx, &event)
		if err != nil {
			c.handleSubmitError(ctx, &event, err)
		} else {
			c.handleSubmitSuccess(ctx, &event, messageID)
		}

		c.consumer.CommitMessages(ctx, msg)
	}
}

func (c *KafkaClient) submitSM(ctx context.Context, event *models.MessageEvent) (string, error) {
	if c.session == nil {
		return "", fmt.Errorf("no active session")
	}

	packet := pdu.NewSubmitSM()
	submitSM, ok := packet.(*pdu.SubmitSM)
	if !ok {
		return "", fmt.Errorf("failed to create SubmitSM PDU")
	}

	// Source Address
	submitSM.SourceAddr.SetTon(byte(event.SourceAddrTON))
	submitSM.SourceAddr.SetNpi(byte(event.SourceAddrNPI))
	_ = submitSM.SourceAddr.SetAddress(event.SourceAddr)

	// Destination Address
	submitSM.DestAddr.SetTon(byte(event.DestAddrTON))
	submitSM.DestAddr.SetNpi(byte(event.DestAddrNPI))
	_ = submitSM.DestAddr.SetAddress(event.DestAddr)

	// Protocol ID (64 for Silent SMS)
	submitSM.ProtocolID = byte(event.ProtocolID)

	// Data Coding
	var encoding data.Encoding
	switch event.DataCoding {
	case 0:
		encoding = data.GSM7BIT
	case 8:
		encoding = data.UCS2
	default:
		encoding = data.GSM7BIT
	}

	// Set message content
	if err := submitSM.Message.SetMessageWithEncoding(event.ShortMessage, encoding); err != nil {
		c.logger.Warn("failed to set message encoding", "error", err)
	}

	// Request DLR
	if c.RequestDLR || event.RegisteredDelivery == 1 {
		submitSM.RegisteredDelivery = 1
	}

	// Store pending message for DLR correlation
	c.pendingMsgs.Store(event.MessageID, event)

	// Submit
	if err := c.session.Transceiver().Submit(submitSM); err != nil {
		return "", fmt.Errorf("smpp submit failed: %w", err)
	}

	// Generate message ID (SMPP is async, we use our own)
	messageID := fmt.Sprintf("%d-%s", time.Now().UnixNano(), event.ID)
	return messageID, nil
}

func (c *KafkaClient) handleSubmitSuccess(ctx context.Context, event *models.MessageEvent, messageID string) {
	c.logger.Info("message submitted", "message_id", messageID, "dest", event.DestAddr)

	// Generate Message CDR
	cdr := models.NewCDRFromMessage(event, "SENT")
	cdr.SentTime = time.Now()
	cdrData, _ := json.Marshal(cdr)
	c.cdrProducer.Publish(ctx, []byte(event.MessageID), cdrData)
}

func (c *KafkaClient) handleSubmitError(ctx context.Context, event *models.MessageEvent, err error) {
	c.logger.Error("submit failed", "message_id", event.MessageID, "error", err)

	// Check if temporary error (retry) or permanent
	if isTemporaryError(err) && event.RetryNumber < 5 {
		// Publish to retry topic
		event.IsRetry = true
		event.RetryNumber++
		retryData, _ := json.Marshal(event)
		c.retryProducer.Publish(ctx, []byte(event.MessageID), retryData)
		c.logger.Info("message queued for retry", "message_id", event.MessageID, "retry", event.RetryNumber)
	} else {
		// Publish failure DLR
		event.Status = models.DLRStatusUndelivered
		event.ErrorCode = 8 // System error
		dlrData, _ := json.Marshal(event)
		c.dlrProducer.Publish(ctx, []byte(event.MessageID), dlrData)

		// Generate failure CDR
		cdr := models.NewCDRFromMessage(event, "FAILED")
		cdrData, _ := json.Marshal(cdr)
		c.cdrProducer.Publish(ctx, []byte(event.MessageID), cdrData)
	}
}

func (c *KafkaClient) handlePDU(p pdu.PDU, responded bool) {
	ctx := context.Background()

	switch pduType := p.(type) {
	case *pdu.DeliverSM:
		c.logger.Info("received deliver_sm")
		c.handleDeliverSM(ctx, pduType, responded)

	case *pdu.SubmitSMResp:
		c.logger.Debug("received submit_sm_resp", "message_id", pduType.MessageID)

	case *pdu.EnquireLink:
		if !responded {
			resp := pduType.GetResponse()
			_ = c.session.Transceiver().Submit(resp)
		}
	}
}

func (c *KafkaClient) handleDeliverSM(ctx context.Context, dlr *pdu.DeliverSM, responded bool) {
	// Check if this is a DLR or MO message
	if dlr.EsmClass&0x04 != 0 { // DLR
		c.processDLR(ctx, dlr)
	} else {
		c.processMO(ctx, dlr)
	}

	// Send response if not auto-responded
	if !responded && c.session != nil {
		resp := dlr.GetResponse()
		_ = c.session.Transceiver().Submit(resp)
	}
}

func (c *KafkaClient) processDLR(ctx context.Context, dlr *pdu.DeliverSM) {
	msg, _ := dlr.Message.GetMessage()
	src := fmt.Sprint(dlr.SourceAddr)
	
	// Parse DLR message to extract status and original message ID
	status, errorCode := parseDLRStatus(msg)

	// Create MessageEvent for DLR
	event := &models.MessageEvent{
		ID:             fmt.Sprintf("dlr-%d", time.Now().UnixNano()),
		MessageID:      extractMessageID(msg),
		SourceAddr:     src,
		DestAddr:       fmt.Sprint(dlr.DestAddr),
		Status:         status,
		ErrorCode:      errorCode,
		OriginProtocol: "SMPP",
		DestNetworkID:  c.NetworkID,
		CreatedAt:      time.Now(),
	}

	// Publish to pre.deliver for routing
	dlrData, _ := json.Marshal(event)
	c.dlrProducer.Publish(ctx, []byte(event.MessageID), dlrData)

	c.logger.Info("processed DLR", "message_id", event.MessageID, "status", status)
}

func (c *KafkaClient) processMO(ctx context.Context, mo *pdu.DeliverSM) {
	msg, _ := mo.Message.GetMessage()
	
	// Create MO MessageEvent
	event := &models.MessageEvent{
		ID:             fmt.Sprintf("mo-%d", time.Now().UnixNano()),
		MessageID:      fmt.Sprintf("%d", time.Now().UnixNano()),
		SourceAddr:     fmt.Sprint(mo.SourceAddr),
		DestAddr:       fmt.Sprint(mo.DestAddr),
		ShortMessage:   msg,
		MOMessage:      true,
		OriginProtocol: "SMPP",
		OriginNetworkID: c.NetworkID,
		CreatedAt:      time.Now(),
	}

	// Publish to pre.message for routing
	producer := messaging.NewProducer(c.kafkaBrokers, messaging.PreMessageTopic, "smpp-mo-"+c.ID)
	defer producer.Close()
	
	moData, _ := json.Marshal(event)
	producer.Publish(ctx, []byte(event.MessageID), moData)

	c.logger.Info("processed MO", "from", event.SourceAddr, "to", event.DestAddr)
}

func (c *KafkaClient) updateStatus(ctx context.Context, status, details string) {
	if c.redisClient == nil {
		return
	}
	
	key := fmt.Sprintf("smpp:status:%d", c.NetworkID)
	val := map[string]string{
		"status":    status,
		"details":   details,
		"lastSeen":  time.Now().UTC().Format(time.RFC3339),
		"networkId": strconv.Itoa(c.NetworkID),
		"addr":      c.Addr,
	}
	
	_ = c.redisClient.Set(ctx, "vas", key, val, 24*time.Hour)
}

func (c *KafkaClient) Close() error {
	c.closing.Store(true)
	
	if c.consumer != nil {
		c.consumer.Close()
	}
	if c.cdrProducer != nil {
		c.cdrProducer.Close()
	}
	if c.dlrProducer != nil {
		c.dlrProducer.Close()
	}
	if c.retryProducer != nil {
		c.retryProducer.Close()
	}
	if c.session != nil {
		c.session.Close()
	}
	return nil
}

// Helper functions

func isTemporaryError(err error) bool {
	// Per PAiCore: codes 6, 27, 31, 32, 34, 45 are temporary
	errStr := err.Error()
	tempCodes := []string{"absentSubscriber", "subscriberBusy", "systemFailure", "timeout"}
	for _, code := range tempCodes {
		if contains(errStr, code) {
			return true
		}
	}
	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func parseDLRStatus(msg string) (string, int) {
	// Parse DLR message format: id:xxx sub:001 dlvrd:001 stat:DELIVRD err:000
	status := models.DLRStatusUnknown
	errorCode := 0

	if contains(msg, "DELIVRD") {
		status = models.DLRStatusDelivered
	} else if contains(msg, "UNDELIV") {
		status = models.DLRStatusUndelivered
	} else if contains(msg, "EXPIRED") {
		status = models.DLRStatusExpired
	} else if contains(msg, "REJECTD") {
		status = models.DLRStatusRejected
	} else if contains(msg, "ACCEPTD") {
		status = models.DLRStatusAccepted
	}

	return status, errorCode
}

func extractMessageID(msg string) string {
	// Extract id:xxx from DLR message
	if idx := indexAfter(msg, "id:"); idx >= 0 {
		end := idx
		for end < len(msg) && msg[end] != ' ' {
			end++
		}
		return msg[idx:end]
	}
	return ""
}

func indexAfter(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i + len(substr)
		}
	}
	return -1
}
