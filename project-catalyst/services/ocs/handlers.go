package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// handleCharge handles direct charging requests
func (s *OCSService) handleCharge(c *gin.Context) {
	var req ChargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check fraud
	fraudReq := &FraudCheckRequest{
		SubscriberID:     req.SubscriberID,
		Amount:           req.Amount,
		ServiceType:      req.ServiceType,
		TransactionCount: 1,
		Timestamp:        time.Now(),
	}

	fraudResult, err := s.fraudDetector.CheckFraud(c.Request.Context(), fraudReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "fraud check failed"})
		return
	}

	if fraudResult.IsFraudulent {
		c.JSON(http.StatusForbidden, gin.H{
			"error":  "transaction blocked",
			"reason": fraudResult.Reasons,
			"action": fraudResult.RecommendedAction,
		})
		return
	}

	// Calculate rate
	rateReq := &RateCalculationRequest{
		ServiceType:  req.ServiceType,
		Amount:       req.Amount,
		Timestamp:    time.Now(),
		SubscriberID: req.SubscriberID,
	}

	rateResp, err := s.ratingEngine.CalculateRate(c.Request.Context(), rateReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "rating calculation failed"})
		return
	}

	// Check and deduct balance
	account, err := s.balanceManager.GetBalance(c.Request.Context(), req.SubscriberID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve balance"})
		return
	}

	// 1. Currency Check
	if account.Currency != req.Currency {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("currency mismatch: expected %s, got %s", account.Currency, req.Currency)})
		return
	}

	sufficient, balance, err := s.balanceManager.CheckBalance(c.Request.Context(), req.SubscriberID, rateResp.TotalAmount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "balance check failed"})
		return
	}

	if !sufficient {
		c.JSON(http.StatusPaymentRequired, ChargeResponse{
			Granted:          false,
			RemainingBalance: balance,
			Message:          "insufficient balance",
		})
		return
	}

	if err := s.balanceManager.DeductBalance(c.Request.Context(), req.SubscriberID, rateResp.TotalAmount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "balance deduction failed"})
		return
	}

	// Update fraud detector patterns
	s.fraudDetector.UpdateUsagePattern(req.SubscriberID, rateResp.TotalAmount, req.ServiceType, nil)

	c.JSON(http.StatusOK, ChargeResponse{
		TransactionID:    generateTransactionID(),
		Granted:          true,
		AmountCharged:    rateResp.TotalAmount,
		RemainingBalance: balance.Sub(rateResp.TotalAmount),
		Message:          "charge successful",
	})
}

// handleReserve handles quota reservation requests
func (s *OCSService) handleReserve(c *gin.Context) {
	var req ReserveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reservation, err := s.balanceManager.ReserveBalance(c.Request.Context(), req.SubscriberID, req.Amount, 30*time.Minute)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ReserveResponse{
		ReservationID: reservation.ReservationID,
		Granted:       true,
		QuotaGranted:  reservation.Amount,
		ValidUntil:    reservation.ExpiresAt,
		Message:       "reservation successful",
	})
}

// handleRelease handles quota release requests
func (s *OCSService) handleRelease(c *gin.Context) {
	var req ReleaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := s.balanceManager.ReleaseReservation(c.Request.Context(), req.ReservationID, req.UsedAmount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ReleaseResponse{
		Success: true,
		Message: "reservation released",
	})
}

// handleBalanceCheck handles balance check requests
func (s *OCSService) handleBalanceCheck(c *gin.Context) {
	var req BalanceCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account, err := s.balanceManager.GetBalance(c.Request.Context(), req.SubscriberID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}

	c.JSON(http.StatusOK, BalanceCheckResponse{
		Account: account,
		Message: "balance retrieved successfully",
	})
}

// handleTopUp handles top-up requests
func (s *OCSService) handleTopUp(c *gin.Context) {
	var req TopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := s.balanceManager.TopUp(c.Request.Context(), req.SubscriberID, req.Amount, "main")
	if err != nil {
		fmt.Printf("TopUp failed: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	account, err := s.balanceManager.GetBalance(c.Request.Context(), req.SubscriberID)
	if err != nil {
		fmt.Printf("GetBalance failed after TopUp: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve updated balance"})
		return
	}

	c.JSON(http.StatusOK, TopUpResponse{
		TransactionID: generateTransactionID(),
		Success:       true,
		NewBalance:    account.MainBalance,
		Message:       "top-up successful",
	})
}

// handleBalanceTransfer handles balance transfer requests
func (s *OCSService) handleBalanceTransfer(c *gin.Context) {
	var req struct {
		FromSubscriberID string          `json:"from_subscriber_id" binding:"required"`
		ToSubscriberID   string          `json:"to_subscriber_id" binding:"required"`
		Amount           decimal.Decimal `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := s.balanceManager.TransferBalance(c.Request.Context(), req.FromSubscriberID, req.ToSubscriberID, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "transfer successful",
	})
}

// handleGetBalance retrieves balance by subscriber ID
func (s *OCSService) handleGetBalance(c *gin.Context) {
	subscriberID := c.Param("subscriberId")

	account, err := s.balanceManager.GetBalance(c.Request.Context(), subscriberID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}

	c.JSON(http.StatusOK, account)
}

// handleGetUsage retrieves usage history
func (s *OCSService) handleGetUsage(c *gin.Context) {
	subscriberID := c.Param("subscriberId")

	sessions, err := s.sessionManager.ListActiveSessions(c.Request.Context(), subscriberID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subscriber_id": subscriberID,
		"sessions":      sessions,
	})
}

// handleGetCDRs retrieves CDRs for a subscriber
func (s *OCSService) handleGetCDRs(c *gin.Context) {
	subscriberID := c.Param("subscriberId")

	// In production, query from database
	c.JSON(http.StatusOK, gin.H{
		"subscriber_id": subscriberID,
		"cdrs":          []CDR{},
	})
}

// handleCreateRatingRule creates a new rating rule
func (s *OCSService) handleCreateRatingRule(c *gin.Context) {
	var rule RatingRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := s.ratingEngine.CreateRatingRule(c.Request.Context(), &rule)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, rule)
}

// handleListRatingRules lists all rating rules
func (s *OCSService) handleListRatingRules(c *gin.Context) {
	var rules []RatingRule
	s.ratingEngine.rulesCache.Range(func(key, value interface{}) bool {
		rules = append(rules, value.(RatingRule))
		return true
	})
	c.JSON(http.StatusOK, gin.H{"rules": rules})
}

// handleCalculateRate calculates rate for given usage
func (s *OCSService) handleCalculateRate(c *gin.Context) {
	var req struct {
		ServiceType  ServiceType     `json:"service_type" binding:"required"`
		Amount       decimal.Decimal `json:"amount" binding:"required"`
		SubscriberID string          `json:"subscriber_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rateReq := &RateCalculationRequest{
		ServiceType:  req.ServiceType,
		Amount:       req.Amount,
		Timestamp:    time.Now(),
		SubscriberID: req.SubscriberID,
	}

	rateResp, err := s.ratingEngine.CalculateRate(c.Request.Context(), rateReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rateResp)
}

// handleSessionStart starts a new charging session
func (s *OCSService) handleSessionStart(c *gin.Context) {
	var req SessionStartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := s.sessionManager.StartSession(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// handleSessionUpdate updates an active session
func (s *OCSService) handleSessionUpdate(c *gin.Context) {
	var req SessionUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := s.sessionManager.UpdateSession(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// handleSessionTerminate terminates a charging session
func (s *OCSService) handleSessionTerminate(c *gin.Context) {
	var req SessionTerminateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := s.sessionManager.TerminateSession(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// handleFraudCheck performs fraud check
func (s *OCSService) handleFraudCheck(c *gin.Context) {
	subscriberID := c.Param("subscriberId")

	req := &FraudCheckRequest{
		SubscriberID:     subscriberID,
		Amount:           decimal.NewFromFloat(100.00),
		ServiceType:      ServiceTypeData,
		TransactionCount: 1,
		Timestamp:        time.Now(),
	}

	result, err := s.fraudDetector.CheckFraud(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// handlePredictDepletion predicts balance depletion
func (s *OCSService) handlePredictDepletion(c *gin.Context) {
	subscriberID := c.Param("subscriberId")

	account, err := s.balanceManager.GetBalance(c.Request.Context(), subscriberID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}

	// Simple prediction based on average daily usage
	// In production, use ML models (ARIMA, LSTM)
	dailyUsage := decimal.NewFromFloat(10.00) // Mock value
	daysRemaining := 0
	if dailyUsage.GreaterThan(decimal.Zero) {
		daysRemaining = int(account.MainBalance.Div(dailyUsage).IntPart())
	}

	predictedDepletion := time.Now().AddDate(0, 0, daysRemaining)
	recommendedTopUp := dailyUsage.Mul(decimal.NewFromInt(7)) // 7 days worth

	prediction := &BalanceDepletionPrediction{
		SubscriberID:       subscriberID,
		CurrentBalance:     account.MainBalance,
		PredictedDepletion: predictedDepletion,
		DaysRemaining:      daysRemaining,
		RecommendedTopUp:   recommendedTopUp,
		Confidence:         0.85,
	}

	c.JSON(http.StatusOK, prediction)
}

// handleListSubscribers retrieval of all subscribers
func (s *OCSService) handleListSubscribers(c *gin.Context) {
	limit := 100 // Default limit, could be from query param
	offset := 0

	accounts, err := s.balanceManager.ListAccounts(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"subscribers": accounts})
}

// handleAdminCharge handles manual debit requests from dashboard
func (s *OCSService) handleAdminCharge(c *gin.Context) {
	var req struct {
		SubscriberID string          `json:"subscriber_id" binding:"required"`
		Amount       decimal.Decimal `json:"amount" binding:"required"`
		Reason       string          `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.balanceManager.DeductBalance(c.Request.Context(), req.SubscriberID, req.Amount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "account debited successfully",
	})
}

// Helper functions

func generateTransactionID() string {
	return fmt.Sprintf("txn-%d", time.Now().UnixNano())
}
