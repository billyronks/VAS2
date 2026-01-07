package main

import (
	"time"

	"github.com/shopspring/decimal"
)

// AccountType represents the type of balance account
type AccountType string

const (
	AccountTypePrepaid  AccountType = "prepaid"
	AccountTypePostpaid AccountType = "postpaid"
)

// AccountStatus represents the current status of an account
type AccountStatus string

const (
	AccountStatusActive    AccountStatus = "active"
	AccountStatusSuspended AccountStatus = "suspended"
	AccountStatusClosed    AccountStatus = "closed"
)

// BucketType represents different types of balance buckets
type BucketType string

const (
	BucketTypeData  BucketType = "data"
	BucketTypeVoice BucketType = "voice"
	BucketTypeSMS   BucketType = "sms"
	BucketTypeVAS   BucketType = "vas"
)

// Unit represents measurement units
type Unit string

const (
	UnitBytes   Unit = "bytes"
	UnitMinutes Unit = "minutes"
	UnitCount   Unit = "count"
)

// BalanceAccount represents a subscriber's balance account
type BalanceAccount struct {
	AccountID          string            `json:"account_id" db:"account_id"`
	SubscriberID       string            `json:"subscriber_id" db:"subscriber_id"`
	AccountType        AccountType       `json:"account_type" db:"account_type"`
	MainBalance        decimal.Decimal   `json:"main_balance" db:"main_balance"`
	BonusBalance       decimal.Decimal   `json:"bonus_balance" db:"bonus_balance"`
	PromotionalBalance decimal.Decimal   `json:"promotional_balance" db:"promotional_balance"`
	Currency           string            `json:"currency" db:"currency"`
	CreditLimit        decimal.Decimal   `json:"credit_limit" db:"credit_limit"`
	BillCycle          int               `json:"bill_cycle" db:"bill_cycle"`
	Status             AccountStatus     `json:"status" db:"status"`
	Buckets            []BalanceBucket   `json:"buckets"`
	ExpiryDate         time.Time         `json:"expiry_date" db:"expiry_date"`
	CreatedAt          time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at" db:"updated_at"`
}

// BalanceBucket represents a specific balance bucket (data, voice, etc.)
type BalanceBucket struct {
	BucketID   string          `json:"bucket_id" db:"bucket_id"`
	AccountID  string          `json:"account_id" db:"account_id"`
	BucketType BucketType      `json:"bucket_type" db:"bucket_type"`
	Quota      decimal.Decimal `json:"quota" db:"quota"`
	Used       decimal.Decimal `json:"used" db:"used"`
	Remaining  decimal.Decimal `json:"remaining" db:"remaining"`
	Unit       Unit            `json:"unit" db:"unit"`
	ExpiryDate time.Time       `json:"expiry_date" db:"expiry_date"`
	Priority   int             `json:"priority" db:"priority"`
}

// ServiceType represents different service types
type ServiceType string

const (
	ServiceTypeData     ServiceType = "data"
	ServiceTypeVoice    ServiceType = "voice"
	ServiceTypeSMS      ServiceType = "sms"
	ServiceTypeVAS      ServiceType = "vas"
	ServiceTypeStreaming ServiceType = "streaming"
)

// PricingModel represents different pricing strategies
type PricingModel string

const (
	PricingModelFlat     PricingModel = "flat"
	PricingModelTiered   PricingModel = "tiered"
	PricingModelTimeBased PricingModel = "time_based"
	PricingModelDistance PricingModel = "distance"
	PricingModelQuality  PricingModel = "quality"
	PricingModelAI       PricingModel = "ai_powered"
)

// RatingRule represents a pricing rule
type RatingRule struct {
	RuleID         string           `json:"rule_id" db:"rule_id"`
	ServiceType    ServiceType      `json:"service_type" db:"service_type"`
	PricingModel   PricingModel     `json:"pricing_model" db:"pricing_model"`
	BaseRate       decimal.Decimal  `json:"base_rate" db:"base_rate"`
	Currency       string           `json:"currency" db:"currency"`
	TierRates      []TierRate       `json:"tier_rates"`
	TimeOfDayRates []TimeOfDayRate  `json:"time_of_day_rates"`
	ValidFrom      time.Time        `json:"valid_from" db:"valid_from"`
	ValidTo        time.Time        `json:"valid_to" db:"valid_to"`
	Priority       int              `json:"priority" db:"priority"`
	Conditions     []Condition      `json:"conditions"`
	AIEnabled      bool             `json:"ai_enabled" db:"ai_enabled"`
	CreatedAt      time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at" db:"updated_at"`
}

// TierRate represents volume-based pricing tiers
type TierRate struct {
	From decimal.Decimal `json:"from"`
	To   decimal.Decimal `json:"to"`
	Rate decimal.Decimal `json:"rate"`
}

// TimeOfDayRate represents time-based pricing
type TimeOfDayRate struct {
	StartHour int             `json:"start_hour"`
	EndHour   int             `json:"end_hour"`
	Rate      decimal.Decimal `json:"rate"`
}

// Condition represents a rule condition
type Condition struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

// SessionStatus represents charging session status
type SessionStatus string

const (
	SessionStatusActive     SessionStatus = "active"
	SessionStatusCompleted  SessionStatus = "completed"
	SessionStatusTerminated SessionStatus = "terminated"
	SessionStatusFailed     SessionStatus = "failed"
)

// ChargingSession represents an active charging session
type ChargingSession struct {
	SessionID     string          `json:"session_id" db:"session_id"`
	SubscriberID  string          `json:"subscriber_id" db:"subscriber_id"`
	AccountID     string          `json:"account_id" db:"account_id"`
	ServiceType   ServiceType     `json:"service_type" db:"service_type"`
	SessionStart  time.Time       `json:"session_start" db:"session_start"`
	SessionEnd    time.Time       `json:"session_end" db:"session_end"`
	QuotaGranted  decimal.Decimal `json:"quota_granted" db:"quota_granted"`
	QuotaUsed     decimal.Decimal `json:"quota_used" db:"quota_used"`
	AmountCharged decimal.Decimal `json:"amount_charged" db:"amount_charged"`
	Currency      string          `json:"currency" db:"currency"`
	Status        SessionStatus   `json:"status" db:"status"`
	ReservationID string          `json:"reservation_id" db:"reservation_id"`
	Updates       []SessionUpdate `json:"updates"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

// SessionUpdate represents a session update event
type SessionUpdate struct {
	UpdateID      string          `json:"update_id"`
	SessionID     string          `json:"session_id"`
	Timestamp     time.Time       `json:"timestamp"`
	UsageAmount   decimal.Decimal `json:"usage_amount"`
	ChargedAmount decimal.Decimal `json:"charged_amount"`
	QuotaGranted  decimal.Decimal `json:"quota_granted"`
}

// CDRStatus represents CDR status
type CDRStatus string

const (
	CDRStatusPending   CDRStatus = "pending"
	CDRStatusProcessed CDRStatus = "processed"
	CDRStatusBilled    CDRStatus = "billed"
	CDRStatusFailed    CDRStatus = "failed"
)

// CDR represents a Call Detail Record
type CDR struct {
	CDRID            string          `json:"cdr_id" db:"cdr_id"`
	SessionID        string          `json:"session_id" db:"session_id"`
	SubscriberID     string          `json:"subscriber_id" db:"subscriber_id"`
	AccountID        string          `json:"account_id" db:"account_id"`
	ServiceType      ServiceType     `json:"service_type" db:"service_type"`
	StartTime        time.Time       `json:"start_time" db:"start_time"`
	EndTime          time.Time       `json:"end_time" db:"end_time"`
	Duration         int64           `json:"duration" db:"duration"`
	Volume           decimal.Decimal `json:"volume" db:"volume"`
	RatedAmount      decimal.Decimal `json:"rated_amount" db:"rated_amount"`
	Currency         string          `json:"currency" db:"currency"`
	TaxAmount        decimal.Decimal `json:"tax_amount" db:"tax_amount"`
	TotalAmount      decimal.Decimal `json:"total_amount" db:"total_amount"`
	RatingRule       string          `json:"rating_rule" db:"rating_rule"`
	Location         GeoLocation     `json:"location"`
	QoS              QualityOfService `json:"qos"`
	Status           CDRStatus       `json:"status" db:"status"`
	BlockchainTxHash string          `json:"blockchain_tx_hash" db:"blockchain_tx_hash"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
}

// GeoLocation represents geographical coordinates
type GeoLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Country   string  `json:"country"`
	City      string  `json:"city"`
}

// QualityOfService represents QoS parameters
type QualityOfService struct {
	Bandwidth int `json:"bandwidth"`
	Latency   int `json:"latency"`
	PacketLoss float64 `json:"packet_loss"`
}

// ChargeRequest represents a charging request
type ChargeRequest struct {
	SubscriberID string          `json:"subscriber_id" binding:"required"`
	ServiceType  ServiceType     `json:"service_type" binding:"required"`
	Amount       decimal.Decimal `json:"amount" binding:"required"`
	Currency     string          `json:"currency" binding:"required"`
	Unit         Unit            `json:"unit" binding:"required"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// ChargeResponse represents a charging response
type ChargeResponse struct {
	TransactionID string          `json:"transaction_id"`
	Granted       bool            `json:"granted"`
	AmountCharged decimal.Decimal `json:"amount_charged"`
	RemainingBalance decimal.Decimal `json:"remaining_balance"`
	Message       string          `json:"message"`
}

// ReserveRequest represents a quota reservation request
type ReserveRequest struct {
	SubscriberID string          `json:"subscriber_id" binding:"required"`
	ServiceType  ServiceType     `json:"service_type" binding:"required"`
	Amount       decimal.Decimal `json:"amount" binding:"required"`
	Unit         Unit            `json:"unit" binding:"required"`
}

// ReserveResponse represents a quota reservation response
type ReserveResponse struct {
	ReservationID string          `json:"reservation_id"`
	Granted       bool            `json:"granted"`
	QuotaGranted  decimal.Decimal `json:"quota_granted"`
	ValidUntil    time.Time       `json:"valid_until"`
	Message       string          `json:"message"`
}

// ReleaseRequest represents a quota release request
type ReleaseRequest struct {
	ReservationID string          `json:"reservation_id" binding:"required"`
	UsedAmount    decimal.Decimal `json:"used_amount"`
}

// ReleaseResponse represents a quota release response
type ReleaseResponse struct {
	Success       bool            `json:"success"`
	RefundedAmount decimal.Decimal `json:"refunded_amount"`
	Message       string          `json:"message"`
}

// BalanceCheckRequest represents a balance check request
type BalanceCheckRequest struct {
	SubscriberID string `json:"subscriber_id" binding:"required"`
}

// BalanceCheckResponse represents a balance check response
type BalanceCheckResponse struct {
	Account *BalanceAccount `json:"account"`
	Message string          `json:"message"`
}

// TopUpRequest represents a top-up request
type TopUpRequest struct {
	SubscriberID string          `json:"subscriber_id" binding:"required"`
	Amount       decimal.Decimal `json:"amount" binding:"required"`
	Currency     string          `json:"currency" binding:"required"`
	PaymentMethod string         `json:"payment_method"`
}

// TopUpResponse represents a top-up response
type TopUpResponse struct {
	TransactionID string          `json:"transaction_id"`
	Success       bool            `json:"success"`
	NewBalance    decimal.Decimal `json:"new_balance"`
	Message       string          `json:"message"`
}

// FraudCheckResult represents fraud detection results
type FraudCheckResult struct {
	SubscriberID  string    `json:"subscriber_id"`
	IsFraudulent  bool      `json:"is_fraudulent"`
	RiskScore     float64   `json:"risk_score"`
	Reasons       []string  `json:"reasons"`
	RecommendedAction string `json:"recommended_action"`
	CheckedAt     time.Time `json:"checked_at"`
}

// BalanceDepletionPrediction represents balance depletion prediction
type BalanceDepletionPrediction struct {
	SubscriberID       string          `json:"subscriber_id"`
	CurrentBalance     decimal.Decimal `json:"current_balance"`
	PredictedDepletion time.Time       `json:"predicted_depletion"`
	DaysRemaining      int             `json:"days_remaining"`
	RecommendedTopUp   decimal.Decimal `json:"recommended_topup"`
	Confidence         float64         `json:"confidence"`
}
