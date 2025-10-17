package core

import (
	"context"
	"strings"
	"time"
)

// MessageProtocol enumerates supported message transports.
type MessageProtocol string

const (
	ProtocolSMPP      MessageProtocol = "SMPP"
	ProtocolHTTP      MessageProtocol = "HTTP"
	ProtocolHTTPS     MessageProtocol = "HTTPS"
	ProtocolSIGTRAN   MessageProtocol = "SIGTRAN"
	ProtocolXMPP      MessageProtocol = "XMPP"
	ProtocolWhatsApp  MessageProtocol = "WHATSAPP"
	ProtocolInstagram MessageProtocol = "INSTAGRAM"
	ProtocolTelegram  MessageProtocol = "TELEGRAM"
	ProtocolMessenger MessageProtocol = "MESSENGER"
	ProtocolViber     MessageProtocol = "VIBER"
	ProtocolRCS       MessageProtocol = "RCS"
	ProtocolVoiceCDR  MessageProtocol = "VOICE_CDR"
)

var protocolLookup = map[string]MessageProtocol{
	string(ProtocolSMPP):      ProtocolSMPP,
	string(ProtocolHTTP):      ProtocolHTTP,
	string(ProtocolHTTPS):     ProtocolHTTPS,
	string(ProtocolSIGTRAN):   ProtocolSIGTRAN,
	string(ProtocolXMPP):      ProtocolXMPP,
	string(ProtocolWhatsApp):  ProtocolWhatsApp,
	string(ProtocolInstagram): ProtocolInstagram,
	string(ProtocolTelegram):  ProtocolTelegram,
	string(ProtocolMessenger): ProtocolMessenger,
	string(ProtocolViber):     ProtocolViber,
	string(ProtocolRCS):       ProtocolRCS,
	string(ProtocolVoiceCDR):  ProtocolVoiceCDR,
}

// ParseProtocol converts a string representation into a known MessageProtocol.
func ParseProtocol(name string) (MessageProtocol, bool) {
	proto, ok := protocolLookup[strings.ToUpper(name)]
	return proto, ok
}

// String returns the textual form of a message protocol.
func (m MessageProtocol) String() string { return string(m) }

// Message represents a unit of work moving through the pipeline.
type Message struct {
	ID          string
	TenantID    string
	Protocol    MessageProtocol
	Source      string
	Destination string
	Payload     []byte
	SubmitTime  time.Time
	Metadata    map[string]string
}

// DeliveryResult captures processing outcome.
type DeliveryResult struct {
	MessageID string
	Status    string
	Error     error
	Latency   time.Duration
	Message   *Message
}

// Handler defines pipeline stage behaviour.
type Handler interface {
	Name() string
	Handle(context.Context, *Message) (*Message, error)
}

// BatchProcessor allows batch processing.
type BatchProcessor interface {
	Name() string
	HandleBatch(context.Context, []*Message) ([]*Message, error)
}
