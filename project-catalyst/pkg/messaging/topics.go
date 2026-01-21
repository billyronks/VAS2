package messaging

import "fmt"

// Kafka Topic Constants per PAiCore SMSC Architecture
const (
	// Core Message Topics
	PreMessageTopic  = "pre.message"   // MO/MT messages before routing
	PreDeliverTopic  = "pre.deliver"   // DLRs before routing to destination
	CDRTopic         = "cdr"           // Call Detail Records
	RetriesTopic     = "retries"       // Messages requiring retry
	ChargingTopic    = "charging.sms"  // OCS/Diameter charging

	// DLR Topics
	HTTPDLRTopic = "http.dlr" // DLRs for HTTP service providers
	SMPPDLRTopic = "smpp.dlr" // DLRs for SMPP service providers

	// Specialized Topics
	HTTPProxyTopic      = "http.proxy"          // HTTP proxy responses
	BroadcastStatsTopic = "broadcast.statistic" // Broadcast metrics

	// Topic Suffixes for Dynamic Topics
	SMPPMessageTopicSuffix     = ".smpp.sms"
	HTTPMessageTopicSuffix     = ".http.sms"
	SS7MessageTopicSuffix      = ".ss7.sms"
	DiameterMessageTopicSuffix = ".diameter.sms"
)

// Consumer Group IDs per PAiCore spec
const (
	RoutingMessageGroupID  = "smsc.routing.message"
	RoutingDeliveryGroupID = "smsc.routing.delivery"
	DBInsertDataCDRGroupID = "smsc.db.insert.data"
	RetriesGroupID         = "smsc.retries"
	SMPPDLRGroupID         = "smsc.smpp.dlr"
	HTTPDLRGroupID         = "smsc.http.dlr"
	HTTPProxyGroupID       = "smsc.http.proxy.message"
	BackendAPIGroupID      = "smsc.backend.api"
	DiameterChargingGroupID = "smsc.diameter.charging"
)

// Group ID Prefixes for per-network consumers
const (
	SMPPMessageGroupIDPrefix     = "smsc.smpp.message."     // + networkId
	HTTPMessageGroupIDPrefix     = "smsc.http.message."     // + networkId
	SS7MessageGroupIDPrefix      = "smsc.ss7.message."      // + networkId
	DiameterMessageGroupIDPrefix = "smsc.diameter.message." // + networkId
)

// NetworkTopic returns the dynamic topic for a network and protocol
func NetworkTopic(networkID string, protocol string) string {
	switch protocol {
	case "SMPP":
		return networkID + SMPPMessageTopicSuffix
	case "HTTP":
		return networkID + HTTPMessageTopicSuffix
	case "SS7":
		return networkID + SS7MessageTopicSuffix
	case "DIAMETER":
		return networkID + DiameterMessageTopicSuffix
	default:
		return networkID + SMPPMessageTopicSuffix
	}
}

// NetworkGroupID returns consumer group for a network
func NetworkGroupID(networkID string, protocol string) string {
	switch protocol {
	case "SMPP":
		return SMPPMessageGroupIDPrefix + networkID
	case "HTTP":
		return HTTPMessageGroupIDPrefix + networkID
	default:
		return SMPPMessageGroupIDPrefix + networkID
	}
}

// AllCoreTopics returns list of static topics to create on startup
func AllCoreTopics() []string {
	return []string{
		PreMessageTopic,
		PreDeliverTopic,
		CDRTopic,
		RetriesTopic,
		ChargingTopic,
		HTTPDLRTopic,
		SMPPDLRTopic,
		HTTPProxyTopic,
		BroadcastStatsTopic,
	}
}

// FormatDynamicTopic formats network-specific topic
func FormatDynamicTopic(networkID int, suffix string) string {
	return fmt.Sprintf("%d%s", networkID, suffix)
}
