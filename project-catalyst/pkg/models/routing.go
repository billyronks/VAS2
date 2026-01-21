package models

import "time"

// RoutingRule defines message routing conditions and actions
// Per PAiCore: Origin → Filters → Actions → Destination
type RoutingRule struct {
	ID          string    `json:"id" bson:"_id"`
	Name        string    `json:"name" bson:"name"`
	Priority    int       `json:"priority" bson:"priority"` // Lower = higher priority
	IsActive    bool      `json:"is_active" bson:"is_active"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at"`

	// Origin - where message comes from
	Origin RoutingOrigin `json:"origin" bson:"origin"`

	// Filters - conditions to match
	Filters RoutingFilters `json:"filters" bson:"filters"`

	// Actions - transformations to apply
	Actions RoutingActions `json:"actions" bson:"actions"`

	// Destinations - ordered by priority
	Destinations []RoutingDestination `json:"destinations" bson:"destinations"`
}

type RoutingOrigin struct {
	NetworkID   int    `json:"network_id" bson:"network_id"`
	NetworkType string `json:"network_type" bson:"network_type"` // SP, GW
	Protocol    string `json:"protocol" bson:"protocol"`         // HTTP, SMPP, SS7
}

type RoutingFilters struct {
	// Regex patterns (optional, empty = match all)
	RegexSourceAddr      string `json:"regex_source_address,omitempty" bson:"regex_source_address,omitempty"`
	RegexSourceAddrTON   string `json:"regex_source_address_ton,omitempty" bson:"regex_source_address_ton,omitempty"`
	RegexSourceAddrNPI   string `json:"regex_source_address_npi,omitempty" bson:"regex_source_address_npi,omitempty"`
	RegexDestAddr        string `json:"regex_destination_address,omitempty" bson:"regex_destination_address,omitempty"`
	RegexDestAddrTON     string `json:"regex_destination_address_ton,omitempty" bson:"regex_destination_address_ton,omitempty"`
	RegexDestAddrNPI     string `json:"regex_destination_address_npi,omitempty" bson:"regex_destination_address_npi,omitempty"`
	RegexIMSI            string `json:"regex_imsi_digits_mask,omitempty" bson:"regex_imsi_digits_mask,omitempty"`
	RegexNetworkNode     string `json:"regex_network_node_number,omitempty" bson:"regex_network_node_number,omitempty"`
	RegexCallingParty    string `json:"regex_calling_party_address,omitempty" bson:"regex_calling_party_address,omitempty"`
	RegexShortMessage    string `json:"regex_short_message,omitempty" bson:"regex_short_message,omitempty"`
	IsSRIResponse        bool   `json:"is_sri_response,omitempty" bson:"is_sri_response,omitempty"`
}

type RoutingActions struct {
	// Address Modifications
	NewSourceAddr            string `json:"new_source_address,omitempty" bson:"new_source_address,omitempty"`
	RemoveSourceAddrPrefix   string `json:"remove_source_address_prefix,omitempty" bson:"remove_source_address_prefix,omitempty"`
	AddSourceAddrPrefix      string `json:"add_source_address_prefix,omitempty" bson:"add_source_address_prefix,omitempty"`
	NewSourceAddrTON         *int   `json:"new_source_address_ton,omitempty" bson:"new_source_address_ton,omitempty"`
	NewSourceAddrNPI         *int   `json:"new_source_address_npi,omitempty" bson:"new_source_address_npi,omitempty"`
	NewDestAddr              string `json:"new_destination_address,omitempty" bson:"new_destination_address,omitempty"`
	RemoveDestAddrPrefix     string `json:"remove_destination_address_prefix,omitempty" bson:"remove_destination_address_prefix,omitempty"`
	AddDestAddrPrefix        string `json:"add_destination_address_prefix,omitempty" bson:"add_destination_address_prefix,omitempty"`
	NewDestAddrTON           *int   `json:"new_destination_address_ton,omitempty" bson:"new_destination_address_ton,omitempty"`
	NewDestAddrNPI           *int   `json:"new_destination_address_npi,omitempty" bson:"new_destination_address_npi,omitempty"`

	// Message Modifications
	NewShortMessage string `json:"new_short_message,omitempty" bson:"new_short_message,omitempty"`

	// SS7 Modifications
	NewGTSCCPAddress string `json:"new_gt_sccp_address_for_mt,omitempty" bson:"new_gt_sccp_address_for_mt,omitempty"`

	// Routing Control
	DropAfterSRIResponse          bool `json:"drop_after_get_map_sri_response,omitempty" bson:"drop_after_get_map_sri_response,omitempty"`
	RerouteAfterSRIResponse       bool `json:"reroute_after_get_map_sri_response,omitempty" bson:"reroute_after_get_map_sri_response,omitempty"`
	RerouteAfterPermanentFailure  bool `json:"reroute_after_get_permanent_failure,omitempty" bson:"reroute_after_get_permanent_failure,omitempty"`
	RerouteAfterTempFailure       bool `json:"reroute_after_get_temp_failure,omitempty" bson:"reroute_after_get_temp_failure,omitempty"`
	CheckSRIResponseInRules       bool `json:"check_sri_response_in_the_rules,omitempty" bson:"check_sri_response_in_the_rules,omitempty"`
}

type RoutingDestination struct {
	Priority    int    `json:"priority" bson:"priority"`
	NetworkID   int    `json:"destination" bson:"destination"`
	NetworkType string `json:"network_type" bson:"network_type"` // SP, GW
	Protocol    string `json:"protocol" bson:"protocol"`
}

// ServiceProvider represents an SMPP or HTTP service provider
type ServiceProvider struct {
	ID            string    `json:"id" bson:"_id"`
	ContactName   string    `json:"contact_name" bson:"contact_name"`
	Email         string    `json:"email" bson:"email"`
	PhoneNumber   string    `json:"phone_number" bson:"phone_number"`
	Protocol      string    `json:"protocol" bson:"protocol"` // SMPP, HTTP
	Status        string    `json:"status" bson:"status"`     // active, stopped
	CreatedAt     time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" bson:"updated_at"`

	// SMPP Config
	ESMEName         string `json:"esme_name,omitempty" bson:"esme_name,omitempty"`
	SystemID         string `json:"system_id,omitempty" bson:"system_id,omitempty"`
	Password         string `json:"password,omitempty" bson:"password,omitempty"`
	SystemType       string `json:"system_type,omitempty" bson:"system_type,omitempty"`
	InterfaceVersion string `json:"interface_version,omitempty" bson:"interface_version,omitempty"`
	SessionsNumber   int    `json:"sessions_number,omitempty" bson:"sessions_number,omitempty"`
	AddressTON       int    `json:"address_ton,omitempty" bson:"address_ton,omitempty"`
	AddressNPI       int    `json:"address_npi,omitempty" bson:"address_npi,omitempty"`
	AddressRange     string `json:"address_range,omitempty" bson:"address_range,omitempty"`
	TPS              int    `json:"tps,omitempty" bson:"tps,omitempty"` // Transactions per second
	Validity         int    `json:"validity,omitempty" bson:"validity,omitempty"`
	EnquireLinkPeriod int   `json:"enquire_link_period,omitempty" bson:"enquire_link_period,omitempty"`
	PDUTimeout       int    `json:"pdu_timeout,omitempty" bson:"pdu_timeout,omitempty"`
	RequestDLR       bool   `json:"request_dlr,omitempty" bson:"request_dlr,omitempty"`

	// HTTP Config
	CallbackURL       string            `json:"callback_url,omitempty" bson:"callback_url,omitempty"`
	AuthType          string            `json:"authentication_type,omitempty" bson:"authentication_type,omitempty"` // Basic, Bearer, API-Key
	CallbackHeaders   map[string]string `json:"callback_headers,omitempty" bson:"callback_headers,omitempty"`

	// Balance (for charging)
	CreditBalance float64 `json:"credit_balance" bson:"credit_balance"`
}

// Gateway represents an MNO/network gateway
type Gateway struct {
	ID        string    `json:"id" bson:"_id"`
	Name      string    `json:"name" bson:"name"`
	NetworkID int       `json:"network_id" bson:"network_id"`
	MCC       string    `json:"mcc" bson:"mcc"`
	MNC       string    `json:"mnc" bson:"mnc"`
	Protocol  string    `json:"protocol" bson:"protocol"` // SMPP, SS7, HTTP
	Status    string    `json:"status" bson:"status"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`

	// SMPP Config
	SMPPAddr       string `json:"smpp_addr,omitempty" bson:"smpp_addr,omitempty"`
	SMPPSystemID   string `json:"smpp_system_id,omitempty" bson:"smpp_system_id,omitempty"`
	SMPPPassword   string `json:"smpp_password,omitempty" bson:"smpp_password,omitempty"`
	SMPPSystemType string `json:"smpp_system_type,omitempty" bson:"smpp_system_type,omitempty"`

	// DLR Settings
	TLVMessageReceiptID   bool `json:"tlv_message_receipt_id" bson:"tlv_message_receipt_id"`
	MessageIDDecimalFormat bool `json:"message_id_decimal_format" bson:"message_id_decimal_format"`
}
