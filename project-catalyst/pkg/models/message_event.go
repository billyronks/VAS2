package models

import "time"

// MessageEvent is the unified message structure used across all SMSC modules
// Per PAiCore architecture: published to Kafka topics for routing, delivery, CDR
type MessageEvent struct {
	// Core Identifiers
	ID        string `json:"id" bson:"_id"`
	MessageID string `json:"message_id" bson:"message_id"`
	SystemID  string `json:"system_id" bson:"system_id"`

	// Addresses (SMPP-style with TON/NPI)
	SourceAddr    string `json:"source_addr" bson:"source_addr"`
	SourceAddrTON int    `json:"source_addr_ton" bson:"source_addr_ton"`
	SourceAddrNPI int    `json:"source_addr_npi" bson:"source_addr_npi"`
	DestAddr      string `json:"destination_addr" bson:"destination_addr"`
	DestAddrTON   int    `json:"dest_addr_ton" bson:"dest_addr_ton"`
	DestAddrNPI   int    `json:"dest_addr_npi" bson:"dest_addr_npi"`

	// Message Content
	ShortMessage       string `json:"short_message" bson:"short_message"`
	DataCoding         int    `json:"data_coding" bson:"data_coding"`
	ESMClass           int    `json:"esm_class" bson:"esm_class"`
	RegisteredDelivery int    `json:"registered_delivery" bson:"registered_delivery"`
	ValidityPeriod     string `json:"validity_period" bson:"validity_period"`
	ProtocolID         int    `json:"protocol_id" bson:"protocol_id"` // 64=Silent SMS

	// Network Routing
	OriginNetworkType string `json:"origin_network_type" bson:"origin_network_type"` // SP, GW
	OriginProtocol    string `json:"origin_protocol" bson:"origin_protocol"`         // HTTP, SMPP
	OriginNetworkID   int    `json:"origin_network_id" bson:"origin_network_id"`
	DestNetworkType   string `json:"dest_network_type" bson:"dest_network_type"`
	DestProtocol      string `json:"dest_protocol" bson:"dest_protocol"`
	DestNetworkID     int    `json:"dest_network_id" bson:"dest_network_id"`
	RoutingID         int    `json:"routing_id" bson:"routing_id"`

	// SS7/Diameter Fields (for advanced routing)
	MSISDN                 string `json:"msisdn,omitempty" bson:"msisdn,omitempty"`
	IMSI                   string `json:"imsi,omitempty" bson:"imsi,omitempty"`
	NetworkNodeNumber      string `json:"network_node_number,omitempty" bson:"network_node_number,omitempty"`
	SCCPCallingPartyAddr   string `json:"sccp_calling_party_address,omitempty" bson:"sccp_calling_party_address,omitempty"`
	SCCPCalledPartyAddr    string `json:"sccp_called_party_address,omitempty" bson:"sccp_called_party_address,omitempty"`
	GlobalTitle            string `json:"global_title,omitempty" bson:"global_title,omitempty"`
	MAPVersion             int    `json:"map_version,omitempty" bson:"map_version,omitempty"`

	// Retry Fields
	IsRetry              bool  `json:"is_retry" bson:"is_retry"`
	RetryDestNetworkID   int   `json:"retry_dest_network_id,omitempty" bson:"retry_dest_network_id,omitempty"`
	RetryNumber          int   `json:"retry_number" bson:"retry_number"`
	IsLastRetry          bool  `json:"is_last_retry" bson:"is_last_retry"`
	IsNetworkNotifyError bool  `json:"is_network_notify_error" bson:"is_network_notify_error"`
	DueDelay             int   `json:"due_delay" bson:"due_delay"`             // Current delay seconds
	AccumulatedTime      int   `json:"accumulated_time" bson:"accumulated_time"` // Total elapsed
	FirstDueDelay        int   `json:"first_due_delay" bson:"first_due_delay"`   // Initial delay
	MaxDueDelay          int   `json:"max_due_delay" bson:"max_due_delay"`       // Max retry time

	// DLR Fields
	Status         string `json:"status,omitempty" bson:"status,omitempty"` // DELIVRD, UNDELIV, EXPIRED
	ErrorCode      int    `json:"error_code,omitempty" bson:"error_code,omitempty"`
	DeliverSMID    string `json:"deliver_sm_id,omitempty" bson:"deliver_sm_id,omitempty"`
	CommandStatus  int    `json:"command_status" bson:"command_status"`
	SequenceNumber int    `json:"sequence_number" bson:"sequence_number"`

	// Routing Flags
	MOMessage          bool `json:"mo_message" bson:"mo_message"`
	IsSRIResponse      bool `json:"is_sri_response" bson:"is_sri_response"`
	CheckSRIResponse   bool `json:"check_sri_response" bson:"check_sri_response"`
	DropMapSRI         bool `json:"drop_map_sri" bson:"drop_map_sri"`
	DropTempFailure    bool `json:"drop_temp_failure" bson:"drop_temp_failure"`

	// Timestamps
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	ReceiveTime int64     `json:"receive_time" bson:"receive_time"` // Unix ms
	SentTime    time.Time `json:"sent_time,omitempty" bson:"sent_time,omitempty"`

	// Multipart SMS
	MsgRefNumber    int `json:"msg_reference_number,omitempty" bson:"msg_reference_number,omitempty"`
	TotalSegment    int `json:"total_segment,omitempty" bson:"total_segment,omitempty"`
	SegmentSequence int `json:"segment_sequence,omitempty" bson:"segment_sequence,omitempty"`
	UDHLength       int `json:"udh_length,omitempty" bson:"udh_length,omitempty"`

	// Optional TLV Parameters
	OptionalParams []TLVParam `json:"optional_parameters,omitempty" bson:"optional_parameters,omitempty"`
}

type TLVParam struct {
	Tag   int    `json:"tag"`
	Value string `json:"value"`
}

// NewMessageEvent creates a new event with defaults
func NewMessageEvent() *MessageEvent {
	return &MessageEvent{
		ID:              generateID(),
		SourceAddrTON:   1, // International
		SourceAddrNPI:   1, // ISDN
		DestAddrTON:     1,
		DestAddrNPI:     1,
		DataCoding:      0, // GSM7
		FirstDueDelay:   5,
		MaxDueDelay:     3600, // 1 hour
		CreatedAt:       time.Now(),
		ReceiveTime:     time.Now().UnixMilli(),
	}
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomSuffix()
}

func randomSuffix() string {
	return time.Now().Format("150405.000000")[7:]
}
