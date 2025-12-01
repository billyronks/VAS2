package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/shopspring/decimal"
)

// SessionManager handles charging session management
type SessionManager struct {
	config         *Config
	client         *dragonfly.Client
	ratingEngine   *RatingEngine
	balanceManager *BalanceManager
	mu             sync.RWMutex
}

func NewSessionManager(config *Config, client *dragonfly.Client) (*SessionManager, error) {
	sm := &SessionManager{
		config: config,
		client: client,
	}

	log.Println("Session Manager initialized successfully")
	return sm, nil
}

// SetDependencies sets the required dependencies
func (sm *SessionManager) SetDependencies(re *RatingEngine, bm *BalanceManager) {
	sm.ratingEngine = re
	sm.balanceManager = bm
}

// StartSession starts a new charging session (CCR-Initial equivalent)
func (sm *SessionManager) StartSession(ctx context.Context, req *SessionStartRequest) (*SessionStartResponse, error) {
	// Generate session ID
	sessionID := uuid.New().String()

	// Check balance availability
	sufficient, balance, err := sm.balanceManager.CheckBalance(ctx, req.SubscriberID, req.RequestedQuota)
	if err != nil {
		return nil, fmt.Errorf("balance check failed: %w", err)
	}

	if !sufficient {
		return &SessionStartResponse{
			SessionID:    sessionID,
			Granted:      false,
			QuotaGranted: decimal.Zero,
			Message:      fmt.Sprintf("Insufficient balance. Available: %s, Requested: %s", balance, req.RequestedQuota),
		}, nil
	}

	// Reserve balance
	reservation, err := sm.balanceManager.ReserveBalance(ctx, req.SubscriberID, req.RequestedQuota, 30*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("reservation failed: %w", err)
	}

	// Create session
	session := &ChargingSession{
		SessionID:     sessionID,
		SubscriberID:  req.SubscriberID,
		AccountID:     req.AccountID,
		ServiceType:   req.ServiceType,
		SessionStart:  time.Now(),
		QuotaGranted:  req.RequestedQuota,
		QuotaUsed:     decimal.Zero,
		AmountCharged: decimal.Zero,
		Currency:      "USD",
		Status:        SessionStatusActive,
		ReservationID: reservation.ReservationID,
		Updates:       []SessionUpdate{},
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Store session in Dragonfly
	if err := sm.client.Set(ctx, req.SubscriberID, sessionID, session, 24*time.Hour); err != nil {
		return nil, fmt.Errorf("failed to store session: %w", err)
	}

	log.Printf("Started session %s for subscriber %s, granted quota: %s",
		sessionID, req.SubscriberID, req.RequestedQuota)

	return &SessionStartResponse{
		SessionID:     sessionID,
		Granted:       true,
		QuotaGranted:  req.RequestedQuota,
		ReservationID: reservation.ReservationID,
		ValidUntil:    reservation.ExpiresAt,
		Message:       "Session started successfully",
	}, nil
}

// UpdateSession updates an active session (CCR-Update equivalent)
func (sm *SessionManager) UpdateSession(ctx context.Context, req *SessionUpdateRequest) (*SessionUpdateResponse, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Get session
	// Get session
	var session ChargingSession
	// Note: In a real multi-tenant system, we'd need tenantID. Assuming default or extracting from context/req if available.
	// Here we might need to scan keys or use a secondary index if we don't have subscriberID.
	// But wait, Dragonfly client Set uses tenantID as part of key.
	// If we don't have subscriberID (which acts as tenantID here?), we can't easily get it.
	// However, the previous code used sessionID as key in a global map.
	// To support lookup by sessionID without subscriberID, we might need a mapping sessionID -> subscriberID.
	// For now, let's assume we can pass "default" tenant or similar if we don't have it, but Set used req.SubscriberID.
	// So we need subscriberID to get the session.
	// But UpdateSession request only has SessionID?
	// If so, we have a problem. We need to store sessionID -> subscriberID mapping or use sessionID as key directly (ignoring tenant isolation for now or using a global prefix).
	// Let's modify Dragonfly client usage to use a global prefix for sessions if needed, or store a lookup.

	// Better approach: Use sessionID as the key suffix, and maybe a fixed tenant "ocs" if we want to find it easily.
	// But the prompt implies multi-tenancy.
	// Let's try to fetch it. If we can't, we might need to redesign how we store it.
	// For this refactor, let's assume we can use a "global" tenant for session lookups or we need to change how we store it.
	// Actually, let's look at `StartSession`. It uses `req.SubscriberID` as tenantID for `Set`.
	// `UpdateSession` request doesn't seem to have SubscriberID.
	// This is a design gap in the original code vs new DB client.
	// I will use a lookup: session:{sessionID} -> subscriberID.

	// Fetch subscriberID for session
	var subscriberID string
	if err := sm.client.Get(ctx, "system", "lookup:session:"+req.SessionID, &subscriberID); err != nil {
		return nil, fmt.Errorf("session lookup failed: %w", err)
	}

	if err := sm.client.Get(ctx, subscriberID, req.SessionID, &session); err != nil {
		return nil, fmt.Errorf("session %s not found: %w", req.SessionID, err)
	}

	// Calculate rate for used quota
	rateReq := &RateCalculationRequest{
		ServiceType:  session.ServiceType,
		Amount:       req.UsedQuota,
		Timestamp:    time.Now(),
		SubscriberID: session.SubscriberID,
	}

	rateResp, err := sm.ratingEngine.CalculateRate(ctx, rateReq)
	if err != nil {
		return nil, fmt.Errorf("rating calculation failed: %w", err)
	}

	// Deduct used amount
	if err := sm.balanceManager.DeductBalance(ctx, session.SubscriberID, rateResp.TotalAmount); err != nil {
		return nil, fmt.Errorf("balance deduction failed: %w", err)
	}

	// Update session
	session.QuotaUsed = session.QuotaUsed.Add(req.UsedQuota)
	session.AmountCharged = session.AmountCharged.Add(rateResp.TotalAmount)

	// Add update record
	update := SessionUpdate{
		UpdateID:      uuid.New().String(),
		SessionID:     req.SessionID,
		Timestamp:     time.Now(),
		UsageAmount:   req.UsedQuota,
		ChargedAmount: rateResp.TotalAmount,
		QuotaGranted:  req.AdditionalQuota,
	}
	session.Updates = append(session.Updates, update)

	// Grant additional quota if requested
	additionalGranted := decimal.Zero
	if req.AdditionalQuota.GreaterThan(decimal.Zero) {
		sufficient, _, err := sm.balanceManager.CheckBalance(ctx, session.SubscriberID, req.AdditionalQuota)
		if err == nil && sufficient {
			reservation, err := sm.balanceManager.ReserveBalance(ctx, session.SubscriberID, req.AdditionalQuota, 30*time.Minute)
			if err == nil {
				session.QuotaGranted = session.QuotaGranted.Add(req.AdditionalQuota)
				session.ReservationID = reservation.ReservationID
				additionalGranted = req.AdditionalQuota
			}
		}
	}

	session.UpdatedAt = time.Now()
	session.UpdatedAt = time.Now()
	if err := sm.client.Set(ctx, session.SubscriberID, req.SessionID, session, 24*time.Hour); err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	log.Printf("Updated session %s: used=%s, charged=%s, additional granted=%s",
		req.SessionID, req.UsedQuota, rateResp.TotalAmount, additionalGranted)

	return &SessionUpdateResponse{
		SessionID:         req.SessionID,
		Success:           true,
		AmountCharged:     rateResp.TotalAmount,
		AdditionalGranted: additionalGranted,
		RemainingQuota:    session.QuotaGranted.Sub(session.QuotaUsed),
		Message:           "Session updated successfully",
	}, nil
}

// TerminateSession terminates a charging session (CCR-Terminate equivalent)
func (sm *SessionManager) TerminateSession(ctx context.Context, req *SessionTerminateRequest) (*SessionTerminateResponse, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Get session
	// Get session
	var session ChargingSession
	var subscriberID string
	if err := sm.client.Get(ctx, "system", "lookup:session:"+req.SessionID, &subscriberID); err != nil {
		return nil, fmt.Errorf("session lookup failed: %w", err)
	}

	if err := sm.client.Get(ctx, subscriberID, req.SessionID, &session); err != nil {
		return nil, fmt.Errorf("session %s not found: %w", req.SessionID, err)
	}

	// Calculate rate for final usage
	finalUsed := req.FinalUsedQuota.Sub(session.QuotaUsed)
	if finalUsed.GreaterThan(decimal.Zero) {
		rateReq := &RateCalculationRequest{
			ServiceType:  session.ServiceType,
			Amount:       finalUsed,
			Timestamp:    time.Now(),
			SubscriberID: session.SubscriberID,
		}

		rateResp, err := sm.ratingEngine.CalculateRate(ctx, rateReq)
		if err != nil {
			return nil, fmt.Errorf("rating calculation failed: %w", err)
		}

		// Deduct final amount
		if err := sm.balanceManager.DeductBalance(ctx, session.SubscriberID, rateResp.TotalAmount); err != nil {
			return nil, fmt.Errorf("balance deduction failed: %w", err)
		}

		session.AmountCharged = session.AmountCharged.Add(rateResp.TotalAmount)
	}

	// Release reservation
	if session.ReservationID != "" {
		sm.balanceManager.ReleaseReservation(ctx, session.ReservationID, decimal.Zero)
	}

	// Update session status
	session.SessionEnd = time.Now()
	session.QuotaUsed = req.FinalUsedQuota
	session.Status = SessionStatusCompleted
	session.UpdatedAt = time.Now()

	sm.client.Set(ctx, session.SubscriberID, req.SessionID, session, 1*time.Hour) // Keep for a bit for history

	// Generate CDR
	cdr := sm.generateCDR(&session)

	// Remove from active sessions after a delay (for CDR processing)
	go func() {
		time.Sleep(5 * time.Minute)
		sm.client.Delete(context.Background(), session.SubscriberID, req.SessionID)
		sm.client.Delete(context.Background(), "system", "lookup:session:"+req.SessionID)
	}()

	log.Printf("Terminated session %s: total used=%s, total charged=%s",
		req.SessionID, req.FinalUsedQuota, session.AmountCharged)

	return &SessionTerminateResponse{
		SessionID:    req.SessionID,
		Success:      true,
		TotalCharged: session.AmountCharged,
		TotalUsed:    req.FinalUsedQuota,
		Duration:     session.SessionEnd.Sub(session.SessionStart),
		CDR:          cdr,
		Message:      "Session terminated successfully",
	}, nil
}

// GetSession retrieves session details
func (sm *SessionManager) GetSession(ctx context.Context, sessionID string) (*ChargingSession, error) {
	var subscriberID string
	if err := sm.client.Get(ctx, "system", "lookup:session:"+sessionID, &subscriberID); err != nil {
		return nil, fmt.Errorf("session lookup failed: %w", err)
	}

	var session ChargingSession
	if err := sm.client.Get(ctx, subscriberID, sessionID, &session); err != nil {
		return nil, fmt.Errorf("session %s not found: %w", sessionID, err)
	}
	return &session, nil
}

// ListActiveSessions lists all active sessions for a subscriber
func (sm *SessionManager) ListActiveSessions(ctx context.Context, subscriberID string) ([]*ChargingSession, error) {
	keys, err := sm.client.GetTenantKeys(ctx, subscriberID)
	if err != nil {
		return nil, err
	}

	sessions := []*ChargingSession{}
	for _, key := range keys {
		var session ChargingSession
		if err := sm.client.Get(ctx, subscriberID, key, &session); err == nil {
			if session.Status == SessionStatusActive {
				sessions = append(sessions, &session)
			}
		}
	}
	return sessions, nil
}

// generateCDR generates a Call Detail Record
func (sm *SessionManager) generateCDR(session *ChargingSession) *CDR {
	duration := session.SessionEnd.Sub(session.SessionStart).Milliseconds()

	cdr := &CDR{
		CDRID:        uuid.New().String(),
		SessionID:    session.SessionID,
		SubscriberID: session.SubscriberID,
		AccountID:    session.AccountID,
		ServiceType:  session.ServiceType,
		StartTime:    session.SessionStart,
		EndTime:      session.SessionEnd,
		Duration:     duration,
		Volume:       session.QuotaUsed,
		RatedAmount:  session.AmountCharged,
		Currency:     session.Currency,
		TaxAmount:    session.AmountCharged.Mul(decimal.NewFromFloat(0.10)),
		TotalAmount:  session.AmountCharged.Mul(decimal.NewFromFloat(1.10)),
		Status:       CDRStatusProcessed,
		CreatedAt:    time.Now(),
	}

	log.Printf("Generated CDR %s for session %s", cdr.CDRID, session.SessionID)

	return cdr
}

// SessionStartRequest represents a session start request
type SessionStartRequest struct {
	SubscriberID   string
	AccountID      string
	ServiceType    ServiceType
	RequestedQuota decimal.Decimal
}

// SessionStartResponse represents a session start response
type SessionStartResponse struct {
	SessionID     string
	Granted       bool
	QuotaGranted  decimal.Decimal
	ReservationID string
	ValidUntil    time.Time
	Message       string
}

// SessionUpdateRequest represents a session update request
type SessionUpdateRequest struct {
	SessionID       string
	UsedQuota       decimal.Decimal
	AdditionalQuota decimal.Decimal
}

// SessionUpdateResponse represents a session update response
type SessionUpdateResponse struct {
	SessionID         string
	Success           bool
	AmountCharged     decimal.Decimal
	AdditionalGranted decimal.Decimal
	RemainingQuota    decimal.Decimal
	Message           string
}

// SessionTerminateRequest represents a session termination request
type SessionTerminateRequest struct {
	SessionID      string
	FinalUsedQuota decimal.Decimal
}

// SessionTerminateResponse represents a session termination response
type SessionTerminateResponse struct {
	SessionID    string
	Success      bool
	TotalCharged decimal.Decimal
	TotalUsed    decimal.Decimal
	Duration     time.Duration
	CDR          *CDR
	Message      string
}
