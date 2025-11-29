package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// RatingEngine handles all pricing and rating calculations
type RatingEngine struct {
	config      *Config
	rulesCache  sync.Map // In-memory cache for rating rules
	aiEngine    *AIPricingEngine
	mu          sync.RWMutex
}

// AIPricingEngine handles AI-powered dynamic pricing
type AIPricingEngine struct {
	enabled bool
	// ML model would be loaded here
}

func NewRatingEngine(config *Config) (*RatingEngine, error) {
	re := &RatingEngine{
		config: config,
		aiEngine: &AIPricingEngine{
			enabled: true, // Feature flag from config
		},
	}

	// Load rating rules into cache
	if err := re.loadRatingRules(); err != nil {
		return nil, fmt.Errorf("failed to load rating rules: %w", err)
	}

	log.Println("Rating Engine initialized successfully")
	return re, nil
}

// loadRatingRules loads all active rating rules into memory
func (re *RatingEngine) loadRatingRules() error {
	// In production, load from database
	// For now, create some default rules

	defaultRules := []RatingRule{
		{
			RuleID:       "rule-data-001",
			ServiceType:  ServiceTypeData,
			PricingModel: PricingModelTiered,
			BaseRate:     decimal.NewFromFloat(0.10), // $0.10 per MB
			Currency:     "USD",
			TierRates: []TierRate{
				{From: decimal.NewFromInt(0), To: decimal.NewFromInt(1000), Rate: decimal.NewFromFloat(0.10)},
				{From: decimal.NewFromInt(1000), To: decimal.NewFromInt(5000), Rate: decimal.NewFromFloat(0.08)},
				{From: decimal.NewFromInt(5000), To: decimal.NewFromInt(-1), Rate: decimal.NewFromFloat(0.05)},
			},
			ValidFrom: time.Now(),
			ValidTo:   time.Now().AddDate(1, 0, 0),
			Priority:  1,
			AIEnabled: true,
		},
		{
			RuleID:       "rule-voice-001",
			ServiceType:  ServiceTypeVoice,
			PricingModel: PricingModelTimeBased,
			BaseRate:     decimal.NewFromFloat(0.15), // $0.15 per minute
			Currency:     "USD",
			TimeOfDayRates: []TimeOfDayRate{
				{StartHour: 0, EndHour: 8, Rate: decimal.NewFromFloat(0.10)},   // Off-peak
				{StartHour: 8, EndHour: 18, Rate: decimal.NewFromFloat(0.15)},  // Peak
				{StartHour: 18, EndHour: 24, Rate: decimal.NewFromFloat(0.12)}, // Evening
			},
			ValidFrom: time.Now(),
			ValidTo:   time.Now().AddDate(1, 0, 0),
			Priority:  1,
			AIEnabled: false,
		},
		{
			RuleID:       "rule-sms-001",
			ServiceType:  ServiceTypeSMS,
			PricingModel: PricingModelFlat,
			BaseRate:     decimal.NewFromFloat(0.05), // $0.05 per SMS
			Currency:     "USD",
			ValidFrom:    time.Now(),
			ValidTo:      time.Now().AddDate(1, 0, 0),
			Priority:     1,
			AIEnabled:    false,
		},
	}

	for _, rule := range defaultRules {
		re.rulesCache.Store(rule.RuleID, rule)
	}

	log.Printf("Loaded %d rating rules into cache", len(defaultRules))
	return nil
}

// CalculateRate calculates the price for a given usage
func (re *RatingEngine) CalculateRate(ctx context.Context, req *RateCalculationRequest) (*RateCalculationResponse, error) {
	startTime := time.Now()

	// Find applicable rating rule
	rule, err := re.findApplicableRule(req.ServiceType, req.Timestamp)
	if err != nil {
		return nil, fmt.Errorf("no applicable rating rule found: %w", err)
	}

	// Calculate base rate
	baseAmount := re.calculateBaseRate(rule, req.Amount, req.Timestamp)

	// Apply AI-powered dynamic pricing if enabled
	if rule.AIEnabled && re.aiEngine.enabled {
		aiAdjustment := re.aiEngine.calculatePriceAdjustment(req)
		baseAmount = baseAmount.Mul(aiAdjustment)
	}

	// Apply taxes
	taxAmount := baseAmount.Mul(decimal.NewFromFloat(0.10)) // 10% tax

	// Calculate total
	totalAmount := baseAmount.Add(taxAmount)

	latency := time.Since(startTime)

	return &RateCalculationResponse{
		RuleID:      rule.RuleID,
		BaseAmount:  baseAmount,
		TaxAmount:   taxAmount,
		TotalAmount: totalAmount,
		Currency:    rule.Currency,
		Latency:     latency,
	}, nil
}

// findApplicableRule finds the best matching rating rule
func (re *RatingEngine) findApplicableRule(serviceType ServiceType, timestamp time.Time) (*RatingRule, error) {
	var bestRule *RatingRule
	highestPriority := -1

	re.rulesCache.Range(func(key, value interface{}) bool {
		rule := value.(RatingRule)

		// Check service type match
		if rule.ServiceType != serviceType {
			return true
		}

		// Check validity period
		if timestamp.Before(rule.ValidFrom) || timestamp.After(rule.ValidTo) {
			return true
		}

		// Check priority
		if rule.Priority > highestPriority {
			highestPriority = rule.Priority
			bestRule = &rule
		}

		return true
	})

	if bestRule == nil {
		return nil, fmt.Errorf("no applicable rule found for service type %s", serviceType)
	}

	return bestRule, nil
}

// calculateBaseRate calculates the base rate based on pricing model
func (re *RatingEngine) calculateBaseRate(rule *RatingRule, amount decimal.Decimal, timestamp time.Time) decimal.Decimal {
	switch rule.PricingModel {
	case PricingModelFlat:
		return rule.BaseRate.Mul(amount)

	case PricingModelTiered:
		return re.calculateTieredRate(rule.TierRates, amount)

	case PricingModelTimeBased:
		return re.calculateTimeBasedRate(rule.TimeOfDayRates, rule.BaseRate, amount, timestamp)

	default:
		return rule.BaseRate.Mul(amount)
	}
}

// calculateTieredRate calculates tiered pricing
func (re *RatingEngine) calculateTieredRate(tiers []TierRate, amount decimal.Decimal) decimal.Decimal {
	totalCost := decimal.Zero

	for _, tier := range tiers {
		// Determine how much falls in this tier
		var tierAmount decimal.Decimal

		if amount.LessThanOrEqual(tier.From) {
			continue
		}

		if tier.To.Equal(decimal.NewFromInt(-1)) || amount.LessThanOrEqual(tier.To) {
			// All remaining amount in this tier
			tierAmount = amount.Sub(tier.From)
		} else {
			// Part of amount in this tier
			tierAmount = tier.To.Sub(tier.From)
		}

		tierCost := tierAmount.Mul(tier.Rate)
		totalCost = totalCost.Add(tierCost)

		if tier.To.Equal(decimal.NewFromInt(-1)) || amount.LessThanOrEqual(tier.To) {
			break
		}
	}

	return totalCost
}

// calculateTimeBasedRate calculates time-of-day pricing
func (re *RatingEngine) calculateTimeBasedRate(timeRates []TimeOfDayRate, baseRate, amount decimal.Decimal, timestamp time.Time) decimal.Decimal {
	hour := timestamp.Hour()

	for _, tr := range timeRates {
		if hour >= tr.StartHour && hour < tr.EndHour {
			return tr.Rate.Mul(amount)
		}
	}

	// Fallback to base rate
	return baseRate.Mul(amount)
}

// CreateRatingRule creates a new rating rule
func (re *RatingEngine) CreateRatingRule(ctx context.Context, rule *RatingRule) error {
	re.mu.Lock()
	defer re.mu.Unlock()

	// Generate rule ID if not provided
	if rule.RuleID == "" {
		rule.RuleID = fmt.Sprintf("rule-%s-%d", rule.ServiceType, time.Now().Unix())
	}

	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()

	// Store in cache
	re.rulesCache.Store(rule.RuleID, *rule)

	// In production, persist to database
	log.Printf("Created rating rule: %s", rule.RuleID)

	return nil
}

// UpdateRatingRule updates an existing rating rule
func (re *RatingEngine) UpdateRatingRule(ctx context.Context, rule *RatingRule) error {
	re.mu.Lock()
	defer re.mu.Unlock()

	_, exists := re.rulesCache.Load(rule.RuleID)
	if !exists {
		return fmt.Errorf("rating rule %s not found", rule.RuleID)
	}

	rule.UpdatedAt = time.Now()
	re.rulesCache.Store(rule.RuleID, *rule)

	log.Printf("Updated rating rule: %s", rule.RuleID)
	return nil
}

// GetRatingRule retrieves a rating rule by ID
func (re *RatingEngine) GetRatingRule(ctx context.Context, ruleID string) (*RatingRule, error) {
	value, exists := re.rulesCache.Load(ruleID)
	if !exists {
		return nil, fmt.Errorf("rating rule %s not found", ruleID)
	}

	rule := value.(RatingRule)
	return &rule, nil
}

// calculatePriceAdjustment applies AI-based price adjustments
func (ai *AIPricingEngine) calculatePriceAdjustment(req *RateCalculationRequest) decimal.Decimal {
	// In production, this would use ML models to predict optimal pricing
	// Factors considered:
	// - Network congestion
	// - Time of day
	// - User behavior patterns
	// - Demand prediction
	// - Competitor pricing

	// For now, return a simple adjustment factor
	hour := req.Timestamp.Hour()

	// Peak hours: increase price by 10%
	if hour >= 8 && hour < 18 {
		return decimal.NewFromFloat(1.10)
	}

	// Off-peak hours: decrease price by 5%
	if hour >= 0 && hour < 6 {
		return decimal.NewFromFloat(0.95)
	}

	// Normal hours: no adjustment
	return decimal.NewFromFloat(1.0)
}

// RateCalculationRequest represents a rate calculation request
type RateCalculationRequest struct {
	ServiceType  ServiceType
	Amount       decimal.Decimal
	Timestamp    time.Time
	SubscriberID string
	Location     *GeoLocation
	QoS          *QualityOfService
}

// RateCalculationResponse represents a rate calculation response
type RateCalculationResponse struct {
	RuleID      string
	BaseAmount  decimal.Decimal
	TaxAmount   decimal.Decimal
	TotalAmount decimal.Decimal
	Currency    string
	Latency     time.Duration
}
