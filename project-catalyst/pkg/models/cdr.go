package models

import "time"

// CDR (Call Detail Record) for billing and analytics
type CDR struct {
	ID            string    `json:"id" bson:"_id"`
	MessageID     string    `json:"message_id" bson:"message_id"`
	Type          string    `json:"type" bson:"type"` // MESSAGE, DLR
	
	// Addresses
	SourceAddr string `json:"source_addr" bson:"source_addr"`
	DestAddr   string `json:"destination_addr" bson:"destination_addr"`
	
	// Network Info
	OriginNetworkID   int    `json:"origin_network_id" bson:"origin_network_id"`
	OriginNetworkType string `json:"origin_network_type" bson:"origin_network_type"`
	OriginProtocol    string `json:"origin_protocol" bson:"origin_protocol"`
	DestNetworkID     int    `json:"dest_network_id" bson:"dest_network_id"`
	DestNetworkType   string `json:"dest_network_type" bson:"dest_network_type"`
	DestProtocol      string `json:"dest_protocol" bson:"dest_protocol"`
	
	// Status
	Status        string `json:"status" bson:"status"` // SENT, DELIVRD, UNDELIV, EXPIRED
	ErrorCode     int    `json:"error_code" bson:"error_code"`
	CommandStatus int    `json:"command_status" bson:"command_status"`
	
	// Billing
	ChargeAmount float64 `json:"charge_amount" bson:"charge_amount"`
	Currency     string  `json:"currency" bson:"currency"`
	
	// Timestamps
	ReceiveTime  time.Time `json:"receive_time" bson:"receive_time"`
	SentTime     time.Time `json:"sent_time" bson:"sent_time"`
	DeliveryTime time.Time `json:"delivery_time,omitempty" bson:"delivery_time,omitempty"`
	CreatedAt    time.Time `json:"created_at" bson:"created_at"`
}

// DLRStatus constants per SMPP spec
const (
	DLRStatusDelivered   = "DELIVRD"
	DLRStatusUndelivered = "UNDELIV"
	DLRStatusExpired     = "EXPIRED"
	DLRStatusDeleted     = "DELETED"
	DLRStatusAccepted    = "ACCEPTD"
	DLRStatusUnknown     = "UNKNOWN"
	DLRStatusRejected    = "REJECTD"
)

// CDRType constants
const (
	CDRTypeMessage = "MESSAGE"
	CDRTypeDLR     = "DLR"
)

// NewCDRFromMessage creates a CDR from MessageEvent
func NewCDRFromMessage(msg *MessageEvent, status string) *CDR {
	return &CDR{
		ID:                generateID(),
		MessageID:         msg.MessageID,
		Type:              CDRTypeMessage,
		SourceAddr:        msg.SourceAddr,
		DestAddr:          msg.DestAddr,
		OriginNetworkID:   msg.OriginNetworkID,
		OriginNetworkType: msg.OriginNetworkType,
		OriginProtocol:    msg.OriginProtocol,
		DestNetworkID:     msg.DestNetworkID,
		DestNetworkType:   msg.DestNetworkType,
		DestProtocol:      msg.DestProtocol,
		Status:            status,
		ErrorCode:         msg.ErrorCode,
		CommandStatus:     msg.CommandStatus,
		ReceiveTime:       time.UnixMilli(msg.ReceiveTime),
		CreatedAt:         time.Now(),
	}
}
