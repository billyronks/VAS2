package resilience

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// CircuitBreaker implements the circuit breaker pattern with ML predictions
type CircuitBreaker struct {
	name            string
	maxRequests     uint32
	interval        time.Duration
	timeout         time.Duration
	readyToTrip     func(counts Counts) bool
	onStateChange   func(name string, from State, to State)
	state           State
	counts          Counts
	expiry          time.Time
	mu              sync.Mutex

	// ML-based enhancements
	failurePrediction *FailurePrediction
	adaptiveThreshold bool
	historicalData    []RequestResult
}

// State represents circuit breaker states
type State int

const (
	StateClosed State = iota
	StateHalfOpen
	StateOpen
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateHalfOpen:
		return "half-open"
	case StateOpen:
		return "open"
	default:
		return "unknown"
	}
}

// Counts holds circuit breaker counts
type Counts struct {
	Requests             uint32
	TotalSuccesses       uint32
	TotalFailures        uint32
	ConsecutiveSuccesses uint32
	ConsecutiveFailures  uint32
}

// RequestResult tracks request outcomes
type RequestResult struct {
	Timestamp time.Time
	Success   bool
	Latency   time.Duration
	Error     error
}

// FailurePrediction uses ML to predict failures
type FailurePrediction struct {
	enabled           bool
	model             *MLPredictionModel
	predictionWindow  time.Duration
	lastPrediction    time.Time
	predictedFailure  bool
	confidence        float64
}

// MLPredictionModel is a simple ML model for failure prediction
type MLPredictionModel struct {
	weights        []float64
	threshold      float64
	features       []string
}

// Settings configures the circuit breaker
type Settings struct {
	Name          string
	MaxRequests   uint32
	Interval      time.Duration
	Timeout       time.Duration
	ReadyToTrip   func(counts Counts) bool
	OnStateChange func(name string, from State, to State)

	// ML settings
	EnablePrediction  bool
	AdaptiveThreshold bool
}

var (
	ErrTooManyRequests = errors.New("too many requests")
	ErrOpenState       = errors.New("circuit breaker is open")
)

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(settings Settings) *CircuitBreaker {
	cb := &CircuitBreaker{
		name:              settings.Name,
		maxRequests:       settings.MaxRequests,
		interval:          settings.Interval,
		timeout:           settings.Timeout,
		readyToTrip:       settings.ReadyToTrip,
		onStateChange:     settings.OnStateChange,
		state:             StateClosed,
		adaptiveThreshold: settings.AdaptiveThreshold,
		historicalData:    make([]RequestResult, 0, 1000),
	}

	if settings.EnablePrediction {
		cb.failurePrediction = &FailurePrediction{
			enabled:          true,
			predictionWindow: 1 * time.Minute,
			model: &MLPredictionModel{
				weights:   []float64{0.3, 0.3, 0.2, 0.2}, // error_rate, latency, consecutive_failures, time_of_day
				threshold: 0.7,
				features:  []string{"error_rate", "avg_latency", "consecutive_failures", "time_of_day"},
			},
		}
	}

	if cb.readyToTrip == nil {
		cb.readyToTrip = defaultReadyToTrip
	}

	return cb
}

// Execute executes a request with circuit breaker protection
func (cb *CircuitBreaker) Execute(req func() (interface{}, error)) (interface{}, error) {
	generation, err := cb.beforeRequest()
	if err != nil {
		return nil, err
	}

	defer func() {
		e := recover()
		if e != nil {
			cb.afterRequest(generation, false)
			panic(e)
		}
	}()

	start := time.Now()
	result, err := req()
	latency := time.Since(start)

	success := err == nil
	cb.afterRequest(generation, success)

	// Record result for ML
	cb.recordResult(RequestResult{
		Timestamp: time.Now(),
		Success:   success,
		Latency:   latency,
		Error:     err,
	})

	return result, err
}

// Call is an alias for Execute
func (cb *CircuitBreaker) Call(req func() (interface{}, error)) (interface{}, error) {
	return cb.Execute(req)
}

// State returns current state
func (cb *CircuitBreaker) State() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	state, _ := cb.currentState(now)
	return state
}

// Counts returns current counts
func (cb *CircuitBreaker) Counts() Counts {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	return cb.counts
}

func (cb *CircuitBreaker) beforeRequest() (uint64, error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	state, generation := cb.currentState(now)

	// Check ML prediction
	if cb.failurePrediction != nil && cb.failurePrediction.enabled {
		if cb.shouldPreemptivelyOpen() {
			return generation, ErrOpenState
		}
	}

	if state == StateOpen {
		return generation, ErrOpenState
	} else if state == StateHalfOpen && cb.counts.Requests >= cb.maxRequests {
		return generation, ErrTooManyRequests
	}

	cb.counts.Requests++
	return generation, nil
}

func (cb *CircuitBreaker) afterRequest(before uint64, success bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	state, generation := cb.currentState(now)
	if generation != before {
		return
	}

	if success {
		cb.onSuccess(state, now)
	} else {
		cb.onFailure(state, now)
	}
}

func (cb *CircuitBreaker) onSuccess(state State, now time.Time) {
	cb.counts.TotalSuccesses++
	cb.counts.ConsecutiveSuccesses++
	cb.counts.ConsecutiveFailures = 0

	if state == StateHalfOpen {
		if cb.counts.ConsecutiveSuccesses >= cb.maxRequests {
			cb.setState(StateClosed, now)
		}
	}
}

func (cb *CircuitBreaker) onFailure(state State, now time.Time) {
	cb.counts.TotalFailures++
	cb.counts.ConsecutiveFailures++
	cb.counts.ConsecutiveSuccesses = 0

	if cb.readyToTrip(cb.counts) {
		cb.setState(StateOpen, now)
	}
}

func (cb *CircuitBreaker) currentState(now time.Time) (State, uint64) {
	switch cb.state {
	case StateClosed:
		if !cb.expiry.IsZero() && cb.expiry.Before(now) {
			cb.toNewGeneration(now)
		}
	case StateOpen:
		if cb.expiry.Before(now) {
			cb.setState(StateHalfOpen, now)
		}
	}
	return cb.state, 0
}

func (cb *CircuitBreaker) setState(state State, now time.Time) {
	if cb.state == state {
		return
	}

	prev := cb.state
	cb.state = state

	cb.toNewGeneration(now)

	if cb.onStateChange != nil {
		cb.onStateChange(cb.name, prev, state)
	}
}

func (cb *CircuitBreaker) toNewGeneration(now time.Time) {
	cb.counts = Counts{}

	var zero time.Time
	switch cb.state {
	case StateClosed:
		if cb.interval == 0 {
			cb.expiry = zero
		} else {
			cb.expiry = now.Add(cb.interval)
		}
	case StateOpen:
		cb.expiry = now.Add(cb.timeout)
	default:
		cb.expiry = zero
	}
}

func (cb *CircuitBreaker) recordResult(result RequestResult) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.historicalData = append(cb.historicalData, result)

	// Keep only last 1000 results
	if len(cb.historicalData) > 1000 {
		cb.historicalData = cb.historicalData[len(cb.historicalData)-1000:]
	}
}

func (cb *CircuitBreaker) shouldPreemptivelyOpen() bool {
	if cb.failurePrediction == nil || !cb.failurePrediction.enabled {
		return false
	}

	// Check if we need new prediction
	now := time.Now()
	if now.Sub(cb.failurePrediction.lastPrediction) < cb.failurePrediction.predictionWindow {
		return cb.failurePrediction.predictedFailure
	}

	// Calculate features from historical data
	features := cb.calculateFeatures()

	// Run ML prediction
	prediction := cb.failurePrediction.model.predict(features)

	cb.failurePrediction.lastPrediction = now
	cb.failurePrediction.predictedFailure = prediction > cb.failurePrediction.model.threshold
	cb.failurePrediction.confidence = prediction

	return cb.failurePrediction.predictedFailure
}

func (cb *CircuitBreaker) calculateFeatures() []float64 {
	if len(cb.historicalData) == 0 {
		return []float64{0, 0, 0, 0}
	}

	// Calculate error rate
	failures := 0
	totalLatency := time.Duration(0)
	for _, result := range cb.historicalData {
		if !result.Success {
			failures++
		}
		totalLatency += result.Latency
	}

	errorRate := float64(failures) / float64(len(cb.historicalData))
	avgLatency := float64(totalLatency.Milliseconds()) / float64(len(cb.historicalData))
	consecutiveFailures := float64(cb.counts.ConsecutiveFailures)
	timeOfDay := float64(time.Now().Hour()) / 24.0

	return []float64{errorRate, avgLatency / 1000.0, consecutiveFailures / 10.0, timeOfDay}
}

func (m *MLPredictionModel) predict(features []float64) float64 {
	if len(features) != len(m.weights) {
		return 0
	}

	sum := 0.0
	for i, feature := range features {
		sum += feature * m.weights[i]
	}

	// Sigmoid activation
	return 1.0 / (1.0 + 2.718281828459045*-sum)
}

func defaultReadyToTrip(counts Counts) bool {
	return counts.ConsecutiveFailures >= 5
}

// GetStats returns circuit breaker statistics
func (cb *CircuitBreaker) GetStats() map[string]interface{} {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	stats := map[string]interface{}{
		"name":                 cb.name,
		"state":                cb.state.String(),
		"total_requests":       cb.counts.Requests,
		"total_successes":      cb.counts.TotalSuccesses,
		"total_failures":       cb.counts.TotalFailures,
		"consecutive_successes": cb.counts.ConsecutiveSuccesses,
		"consecutive_failures":  cb.counts.ConsecutiveFailures,
	}

	if cb.counts.Requests > 0 {
		stats["success_rate"] = fmt.Sprintf("%.2f%%", float64(cb.counts.TotalSuccesses)/float64(cb.counts.Requests)*100)
	}

	if cb.failurePrediction != nil && cb.failurePrediction.enabled {
		stats["ml_prediction_enabled"] = true
		stats["predicted_failure"] = cb.failurePrediction.predictedFailure
		stats["prediction_confidence"] = fmt.Sprintf("%.2f%%", cb.failurePrediction.confidence*100)
	}

	return stats
}

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	rate       float64
	burst      int
	tokens     float64
	lastUpdate time.Time
	mu         sync.Mutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rate float64, burst int) *RateLimiter {
	return &RateLimiter{
		rate:       rate,
		burst:      burst,
		tokens:     float64(burst),
		lastUpdate: time.Now(),
	}
}

// Allow checks if request is allowed
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastUpdate).Seconds()

	rl.tokens += elapsed * rl.rate
	if rl.tokens > float64(rl.burst) {
		rl.tokens = float64(rl.burst)
	}
	rl.lastUpdate = now

	if rl.tokens >= 1 {
		rl.tokens--
		return true
	}

	return false
}

// Retry implements exponential backoff with jitter
type Retry struct {
	maxRetries  int
	initialDelay time.Duration
	maxDelay    time.Duration
	multiplier  float64
}

// NewRetry creates a new retry policy
func NewRetry(maxRetries int, initialDelay, maxDelay time.Duration) *Retry {
	return &Retry{
		maxRetries:   maxRetries,
		initialDelay: initialDelay,
		maxDelay:     maxDelay,
		multiplier:   2.0,
	}
}

// Do executes function with retries
func (r *Retry) Do(ctx context.Context, fn func() error) error {
	var err error
	delay := r.initialDelay

	for attempt := 0; attempt <= r.maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}

		err = fn()
		if err == nil {
			return nil
		}

		if attempt < r.maxRetries {
			delay = time.Duration(float64(delay) * r.multiplier)
			if delay > r.maxDelay {
				delay = r.maxDelay
			}
		}
	}

	return fmt.Errorf("max retries exceeded: %w", err)
}
