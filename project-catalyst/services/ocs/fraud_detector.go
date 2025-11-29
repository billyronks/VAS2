package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// FraudDetector handles fraud detection using ML algorithms
type FraudDetector struct {
	config        *Config
	usageHistory  sync.Map // Historical usage patterns
	alerts        sync.Map // Active fraud alerts
	thresholds    *FraudThresholds
	mu            sync.RWMutex
}

// FraudThresholds defines fraud detection thresholds
type FraudThresholds struct {
	MaxDailySpend        decimal.Decimal // Maximum daily spending
	MaxHourlyTransactions int             // Maximum transactions per hour
	VelocityThreshold    float64         // Spending velocity threshold
	LocationRadius       float64         // Maximum distance for location anomaly (km)
	AnomalyScore         float64         // ML anomaly detection threshold
}

// UsagePattern represents historical usage pattern
type UsagePattern struct {
	SubscriberID       string
	DailyAverage       decimal.Decimal
	HourlyAverage      decimal.Decimal
	TypicalLocations   []GeoLocation
	TypicalServiceTypes []ServiceType
	LastUpdated        time.Time
}

// FraudAlert represents a fraud detection alert
type FraudAlert struct {
	AlertID       string
	SubscriberID  string
	AlertType     string
	RiskScore     float64
	Reasons       []string
	DetectedAt    time.Time
	Status        string
	Action        string
}

func NewFraudDetector(config *Config) (*FraudDetector, error) {
	fd := &FraudDetector{
		config: config,
		thresholds: &FraudThresholds{
			MaxDailySpend:        decimal.NewFromFloat(1000.00),
			MaxHourlyTransactions: 100,
			VelocityThreshold:    5.0, // 5x normal spending
			LocationRadius:       500, // 500km
			AnomalyScore:         0.8, // 80% confidence threshold
		},
	}

	// Initialize with some baseline patterns
	fd.initializeBaselinePatterns()

	log.Println("Fraud Detector initialized successfully")
	return fd, nil
}

// initializeBaselinePatterns creates baseline usage patterns
func (fd *FraudDetector) initializeBaselinePatterns() {
	patterns := []UsagePattern{
		{
			SubscriberID:  "sub-001",
			DailyAverage:  decimal.NewFromFloat(10.00),
			HourlyAverage: decimal.NewFromFloat(0.50),
			TypicalLocations: []GeoLocation{
				{Latitude: 37.7749, Longitude: -122.4194, City: "San Francisco"},
			},
			TypicalServiceTypes: []ServiceType{ServiceTypeData, ServiceTypeSMS},
			LastUpdated:        time.Now(),
		},
	}

	for _, pattern := range patterns {
		fd.usageHistory.Store(pattern.SubscriberID, pattern)
	}
}

// CheckFraud performs comprehensive fraud checks
func (fd *FraudDetector) CheckFraud(ctx context.Context, req *FraudCheckRequest) (*FraudCheckResult, error) {
	reasons := []string{}
	riskScore := 0.0

	// 1. Velocity Check - Spending rate anomaly
	velocityRisk, velocityReasons := fd.checkVelocity(req)
	riskScore += velocityRisk
	reasons = append(reasons, velocityReasons...)

	// 2. Daily Spending Limit Check
	dailyRisk, dailyReasons := fd.checkDailyLimit(req)
	riskScore += dailyRisk
	reasons = append(reasons, dailyReasons...)

	// 3. Hourly Transaction Frequency Check
	frequencyRisk, frequencyReasons := fd.checkTransactionFrequency(req)
	riskScore += frequencyRisk
	reasons = append(reasons, frequencyReasons...)

	// 4. Location Anomaly Check
	if req.Location != nil {
		locationRisk, locationReasons := fd.checkLocationAnomaly(req)
		riskScore += locationRisk
		reasons = append(reasons, locationReasons...)
	}

	// 5. Service Type Anomaly
	serviceRisk, serviceReasons := fd.checkServiceTypeAnomaly(req)
	riskScore += serviceRisk
	reasons = append(reasons, serviceReasons...)

	// 6. ML-based Anomaly Detection (simulated)
	mlRisk, mlReasons := fd.checkMLAnomaly(req)
	riskScore += mlRisk
	reasons = append(reasons, mlReasons...)

	// Normalize risk score to 0-1 range
	riskScore = math.Min(riskScore/6.0, 1.0)

	// Determine if fraudulent
	isFraudulent := riskScore >= fd.thresholds.AnomalyScore

	// Determine recommended action
	action := fd.determineAction(riskScore)

	// Create alert if fraudulent
	if isFraudulent {
		fd.createFraudAlert(req.SubscriberID, riskScore, reasons, action)
	}

	result := &FraudCheckResult{
		SubscriberID:      req.SubscriberID,
		IsFraudulent:      isFraudulent,
		RiskScore:         riskScore,
		Reasons:           reasons,
		RecommendedAction: action,
		CheckedAt:         time.Now(),
	}

	log.Printf("Fraud check for %s: fraudulent=%v, risk=%.2f, action=%s",
		req.SubscriberID, isFraudulent, riskScore, action)

	return result, nil
}

// checkVelocity checks for abnormal spending velocity
func (fd *FraudDetector) checkVelocity(req *FraudCheckRequest) (float64, []string) {
	reasons := []string{}
	risk := 0.0

	// Get historical pattern
	value, exists := fd.usageHistory.Load(req.SubscriberID)
	if !exists {
		// New subscriber, create baseline
		return 0.0, reasons
	}

	pattern := value.(UsagePattern)

	// Calculate spending rate
	currentRate := req.Amount.Div(decimal.NewFromFloat(1.0)) // per hour
	normalRate := pattern.HourlyAverage

	if normalRate.GreaterThan(decimal.Zero) {
		velocity := currentRate.Div(normalRate).InexactFloat64()

		if velocity > fd.thresholds.VelocityThreshold {
			risk = 0.7
			reasons = append(reasons, fmt.Sprintf("Spending velocity %.1fx higher than normal", velocity))
		}
	}

	return risk, reasons
}

// checkDailyLimit checks if daily spending exceeds threshold
func (fd *FraudDetector) checkDailyLimit(req *FraudCheckRequest) (float64, []string) {
	reasons := []string{}
	risk := 0.0

	if req.Amount.GreaterThan(fd.thresholds.MaxDailySpend) {
		risk = 1.0
		reasons = append(reasons, fmt.Sprintf("Daily spending %.2f exceeds limit %.2f",
			req.Amount, fd.thresholds.MaxDailySpend))
	}

	return risk, reasons
}

// checkTransactionFrequency checks transaction frequency
func (fd *FraudDetector) checkTransactionFrequency(req *FraudCheckRequest) (float64, []string) {
	reasons := []string{}
	risk := 0.0

	// In production, query actual transaction count from database
	// For now, simulate
	transactionCount := req.TransactionCount

	if transactionCount > fd.thresholds.MaxHourlyTransactions {
		risk = 0.8
		reasons = append(reasons, fmt.Sprintf("Transaction frequency %d/hour exceeds limit %d",
			transactionCount, fd.thresholds.MaxHourlyTransactions))
	}

	return risk, reasons
}

// checkLocationAnomaly checks for unusual location
func (fd *FraudDetector) checkLocationAnomaly(req *FraudCheckRequest) (float64, []string) {
	reasons := []string{}
	risk := 0.0

	value, exists := fd.usageHistory.Load(req.SubscriberID)
	if !exists {
		return 0.0, reasons
	}

	pattern := value.(UsagePattern)

	// Check distance from typical locations
	minDistance := math.MaxFloat64
	for _, typicalLoc := range pattern.TypicalLocations {
		distance := calculateDistance(
			req.Location.Latitude, req.Location.Longitude,
			typicalLoc.Latitude, typicalLoc.Longitude,
		)
		if distance < minDistance {
			minDistance = distance
		}
	}

	if minDistance > fd.thresholds.LocationRadius {
		risk = 0.6
		reasons = append(reasons, fmt.Sprintf("Location %.0fkm away from typical locations", minDistance))
	}

	return risk, reasons
}

// checkServiceTypeAnomaly checks for unusual service usage
func (fd *FraudDetector) checkServiceTypeAnomaly(req *FraudCheckRequest) (float64, []string) {
	reasons := []string{}
	risk := 0.0

	value, exists := fd.usageHistory.Load(req.SubscriberID)
	if !exists {
		return 0.0, reasons
	}

	pattern := value.(UsagePattern)

	// Check if service type is typical
	isTypical := false
	for _, typical := range pattern.TypicalServiceTypes {
		if typical == req.ServiceType {
			isTypical = true
			break
		}
	}

	if !isTypical {
		risk = 0.3
		reasons = append(reasons, fmt.Sprintf("Unusual service type: %s", req.ServiceType))
	}

	return risk, reasons
}

// checkMLAnomaly performs ML-based anomaly detection (simulated)
func (fd *FraudDetector) checkMLAnomaly(req *FraudCheckRequest) (float64, []string) {
	reasons := []string{}
	risk := 0.0

	// In production, this would use actual ML models (Isolation Forest, etc.)
	// For now, simulate based on multiple factors

	value, exists := fd.usageHistory.Load(req.SubscriberID)
	if !exists {
		return 0.0, reasons
	}

	pattern := value.(UsagePattern)

	// Simple anomaly score based on deviation from average
	deviation := req.Amount.Sub(pattern.DailyAverage).Abs().Div(pattern.DailyAverage.Add(decimal.NewFromFloat(1.0)))
	anomalyScore := deviation.InexactFloat64()

	if anomalyScore > 3.0 {
		risk = 0.5
		reasons = append(reasons, "ML model detected anomalous behavior pattern")
	}

	return risk, reasons
}

// determineAction determines recommended action based on risk score
func (fd *FraudDetector) determineAction(riskScore float64) string {
	if riskScore >= 0.9 {
		return "BLOCK_IMMEDIATELY"
	} else if riskScore >= 0.7 {
		return "TEMPORARY_SUSPEND"
	} else if riskScore >= 0.5 {
		return "REQUIRE_AUTHENTICATION"
	} else if riskScore >= 0.3 {
		return "ALERT_ONLY"
	}
	return "ALLOW"
}

// createFraudAlert creates a fraud alert
func (fd *FraudDetector) createFraudAlert(subscriberID string, riskScore float64, reasons []string, action string) {
	alert := &FraudAlert{
		AlertID:      fmt.Sprintf("alert-%s-%d", subscriberID, time.Now().Unix()),
		SubscriberID: subscriberID,
		AlertType:    "FRAUD_DETECTED",
		RiskScore:    riskScore,
		Reasons:      reasons,
		DetectedAt:   time.Now(),
		Status:       "ACTIVE",
		Action:       action,
	}

	fd.alerts.Store(alert.AlertID, *alert)

	log.Printf("Created fraud alert %s for subscriber %s (risk=%.2f, action=%s)",
		alert.AlertID, subscriberID, riskScore, action)
}

// UpdateUsagePattern updates the usage pattern for a subscriber
func (fd *FraudDetector) UpdateUsagePattern(subscriberID string, amount decimal.Decimal, serviceType ServiceType, location *GeoLocation) {
	fd.mu.Lock()
	defer fd.mu.Unlock()

	value, exists := fd.usageHistory.Load(subscriberID)

	var pattern UsagePattern
	if exists {
		pattern = value.(UsagePattern)
	} else {
		pattern = UsagePattern{
			SubscriberID:        subscriberID,
			DailyAverage:        decimal.Zero,
			HourlyAverage:       decimal.Zero,
			TypicalLocations:    []GeoLocation{},
			TypicalServiceTypes: []ServiceType{},
		}
	}

	// Update averages (simple moving average)
	pattern.DailyAverage = pattern.DailyAverage.Mul(decimal.NewFromFloat(0.9)).Add(amount.Mul(decimal.NewFromFloat(0.1)))
	pattern.HourlyAverage = pattern.DailyAverage.Div(decimal.NewFromInt(24))

	// Update typical service types
	found := false
	for _, st := range pattern.TypicalServiceTypes {
		if st == serviceType {
			found = true
			break
		}
	}
	if !found {
		pattern.TypicalServiceTypes = append(pattern.TypicalServiceTypes, serviceType)
	}

	// Update typical locations
	if location != nil {
		pattern.TypicalLocations = append(pattern.TypicalLocations, *location)
		// Keep only last 10 locations
		if len(pattern.TypicalLocations) > 10 {
			pattern.TypicalLocations = pattern.TypicalLocations[len(pattern.TypicalLocations)-10:]
		}
	}

	pattern.LastUpdated = time.Now()

	fd.usageHistory.Store(subscriberID, pattern)
}

// calculateDistance calculates distance between two coordinates (Haversine formula)
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371 // km

	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

// FraudCheckRequest represents a fraud check request
type FraudCheckRequest struct {
	SubscriberID     string
	Amount           decimal.Decimal
	ServiceType      ServiceType
	Location         *GeoLocation
	TransactionCount int
	Timestamp        time.Time
}
