package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// BalanceManager handles all balance-related operations
type BalanceManager struct {
	config         *Config
	accounts       sync.Map // In-memory cache for balance accounts
	reservations   sync.Map // Active reservations
	mu             sync.RWMutex
}

// BalanceReservation represents a temporary balance hold
type BalanceReservation struct {
	ReservationID string
	AccountID     string
	SubscriberID  string
	Amount        decimal.Decimal
	ReservedAt    time.Time
	ExpiresAt     time.Time
	Status        string
}

func NewBalanceManager(config *Config) (*BalanceManager, error) {
	bm := &BalanceManager{
		config: config,
	}

	// Initialize with some test accounts
	if err := bm.initializeTestAccounts(); err != nil {
		return nil, fmt.Errorf("failed to initialize test accounts: %w", err)
	}

	log.Println("Balance Manager initialized successfully")
	return bm, nil
}

// initializeTestAccounts creates some test balance accounts
func (bm *BalanceManager) initializeTestAccounts() error {
	testAccounts := []BalanceAccount{
		{
			AccountID:          "acc-001",
			SubscriberID:       "sub-001",
			AccountType:        AccountTypePrepaid,
			MainBalance:        decimal.NewFromFloat(100.00),
			BonusBalance:       decimal.NewFromFloat(10.00),
			PromotionalBalance: decimal.NewFromFloat(5.00),
			Currency:           "USD",
			Status:             AccountStatusActive,
			ExpiryDate:         time.Now().AddDate(1, 0, 0),
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
			Buckets: []BalanceBucket{
				{
					BucketID:   "bucket-data-001",
					AccountID:  "acc-001",
					BucketType: BucketTypeData,
					Quota:      decimal.NewFromInt(10240), // 10GB in MB
					Used:       decimal.NewFromInt(2048),  // 2GB used
					Remaining:  decimal.NewFromInt(8192),  // 8GB remaining
					Unit:       UnitBytes,
					ExpiryDate: time.Now().AddDate(0, 1, 0),
					Priority:   1,
				},
			},
		},
		{
			AccountID:    "acc-002",
			SubscriberID: "sub-002",
			AccountType:  AccountTypePostpaid,
			MainBalance:  decimal.NewFromFloat(0.00),
			CreditLimit:  decimal.NewFromFloat(500.00),
			Currency:     "USD",
			Status:       AccountStatusActive,
			BillCycle:    1,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
	}

	for _, acc := range testAccounts {
		bm.accounts.Store(acc.SubscriberID, acc)
	}

	log.Printf("Initialized %d test accounts", len(testAccounts))
	return nil
}

// GetBalance retrieves the balance for a subscriber
func (bm *BalanceManager) GetBalance(ctx context.Context, subscriberID string) (*BalanceAccount, error) {
	value, exists := bm.accounts.Load(subscriberID)
	if !exists {
		return nil, fmt.Errorf("account not found for subscriber %s", subscriberID)
	}

	account := value.(BalanceAccount)
	return &account, nil
}

// CheckBalance checks if sufficient balance is available
func (bm *BalanceManager) CheckBalance(ctx context.Context, subscriberID string, amount decimal.Decimal) (bool, decimal.Decimal, error) {
	account, err := bm.GetBalance(ctx, subscriberID)
	if err != nil {
		return false, decimal.Zero, err
	}

	// Check account status
	if account.Status != AccountStatusActive {
		return false, decimal.Zero, fmt.Errorf("account is not active")
	}

	// Calculate total available balance
	totalBalance := account.MainBalance.Add(account.BonusBalance).Add(account.PromotionalBalance)

	// For postpaid, consider credit limit
	if account.AccountType == AccountTypePostpaid {
		totalBalance = totalBalance.Add(account.CreditLimit)
	}

	sufficient := totalBalance.GreaterThanOrEqual(amount)
	return sufficient, totalBalance, nil
}

// DeductBalance deducts amount from subscriber's balance
func (bm *BalanceManager) DeductBalance(ctx context.Context, subscriberID string, amount decimal.Decimal) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	account, err := bm.GetBalance(ctx, subscriberID)
	if err != nil {
		return err
	}

	// Deduct from balances in priority order: promotional -> bonus -> main
	remaining := amount

	// 1. Deduct from promotional balance
	if account.PromotionalBalance.GreaterThan(decimal.Zero) {
		if account.PromotionalBalance.GreaterThanOrEqual(remaining) {
			account.PromotionalBalance = account.PromotionalBalance.Sub(remaining)
			remaining = decimal.Zero
		} else {
			remaining = remaining.Sub(account.PromotionalBalance)
			account.PromotionalBalance = decimal.Zero
		}
	}

	// 2. Deduct from bonus balance
	if remaining.GreaterThan(decimal.Zero) && account.BonusBalance.GreaterThan(decimal.Zero) {
		if account.BonusBalance.GreaterThanOrEqual(remaining) {
			account.BonusBalance = account.BonusBalance.Sub(remaining)
			remaining = decimal.Zero
		} else {
			remaining = remaining.Sub(account.BonusBalance)
			account.BonusBalance = decimal.Zero
		}
	}

	// 3. Deduct from main balance
	if remaining.GreaterThan(decimal.Zero) {
		if account.MainBalance.GreaterThanOrEqual(remaining) {
			account.MainBalance = account.MainBalance.Sub(remaining)
			remaining = decimal.Zero
		} else {
			// Insufficient balance
			if account.AccountType == AccountTypePrepaid {
				return fmt.Errorf("insufficient balance")
			}
			// For postpaid, allow negative balance up to credit limit
			account.MainBalance = account.MainBalance.Sub(remaining)
		}
	}

	account.UpdatedAt = time.Now()
	bm.accounts.Store(subscriberID, *account)

	log.Printf("Deducted %.2f from subscriber %s, new balance: %.2f",
		amount, subscriberID, account.MainBalance)

	return nil
}

// ReserveBalance reserves balance for future deduction
func (bm *BalanceManager) ReserveBalance(ctx context.Context, subscriberID string, amount decimal.Decimal, duration time.Duration) (*BalanceReservation, error) {
	// Check if sufficient balance available
	sufficient, _, err := bm.CheckBalance(ctx, subscriberID, amount)
	if err != nil {
		return nil, err
	}

	if !sufficient {
		return nil, fmt.Errorf("insufficient balance for reservation")
	}

	account, err := bm.GetBalance(ctx, subscriberID)
	if err != nil {
		return nil, err
	}

	// Create reservation
	reservation := &BalanceReservation{
		ReservationID: uuid.New().String(),
		AccountID:     account.AccountID,
		SubscriberID:  subscriberID,
		Amount:        amount,
		ReservedAt:    time.Now(),
		ExpiresAt:     time.Now().Add(duration),
		Status:        "active",
	}

	bm.reservations.Store(reservation.ReservationID, *reservation)

	log.Printf("Reserved %.2f for subscriber %s (reservation: %s)",
		amount, subscriberID, reservation.ReservationID)

	return reservation, nil
}

// ReleaseReservation releases a balance reservation
func (bm *BalanceManager) ReleaseReservation(ctx context.Context, reservationID string, usedAmount decimal.Decimal) error {
	value, exists := bm.reservations.Load(reservationID)
	if !exists {
		return fmt.Errorf("reservation %s not found", reservationID)
	}

	reservation := value.(BalanceReservation)

	// Deduct the used amount
	if usedAmount.GreaterThan(decimal.Zero) {
		if err := bm.DeductBalance(ctx, reservation.SubscriberID, usedAmount); err != nil {
			return err
		}
	}

	// Remove reservation
	bm.reservations.Delete(reservationID)

	log.Printf("Released reservation %s, deducted %.2f", reservationID, usedAmount)

	return nil
}

// TopUp adds balance to subscriber's account
func (bm *BalanceManager) TopUp(ctx context.Context, subscriberID string, amount decimal.Decimal, transactionType string) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	account, err := bm.GetBalance(ctx, subscriberID)
	if err != nil {
		return err
	}

	// Add to appropriate balance based on transaction type
	switch transactionType {
	case "main":
		account.MainBalance = account.MainBalance.Add(amount)
	case "bonus":
		account.BonusBalance = account.BonusBalance.Add(amount)
	case "promotional":
		account.PromotionalBalance = account.PromotionalBalance.Add(amount)
	default:
		account.MainBalance = account.MainBalance.Add(amount)
	}

	account.UpdatedAt = time.Now()
	bm.accounts.Store(subscriberID, *account)

	log.Printf("Topped up %.2f to subscriber %s, new balance: %.2f",
		amount, subscriberID, account.MainBalance)

	return nil
}

// TransferBalance transfers balance between subscribers
func (bm *BalanceManager) TransferBalance(ctx context.Context, fromSubscriberID, toSubscriberID string, amount decimal.Decimal) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	// Check source balance
	sufficient, _, err := bm.CheckBalance(ctx, fromSubscriberID, amount)
	if err != nil {
		return err
	}

	if !sufficient {
		return fmt.Errorf("insufficient balance for transfer")
	}

	// Deduct from source
	if err := bm.DeductBalance(ctx, fromSubscriberID, amount); err != nil {
		return err
	}

	// Add to destination
	if err := bm.TopUp(ctx, toSubscriberID, amount, "main"); err != nil {
		// Rollback: add back to source
		bm.TopUp(ctx, fromSubscriberID, amount, "main")
		return err
	}

	log.Printf("Transferred %.2f from %s to %s", amount, fromSubscriberID, toSubscriberID)

	return nil
}

// UpdateBucket updates usage in a balance bucket
func (bm *BalanceManager) UpdateBucket(ctx context.Context, subscriberID string, bucketType BucketType, usedAmount decimal.Decimal) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	account, err := bm.GetBalance(ctx, subscriberID)
	if err != nil {
		return err
	}

	// Find matching bucket
	for i, bucket := range account.Buckets {
		if bucket.BucketType == bucketType {
			bucket.Used = bucket.Used.Add(usedAmount)
			bucket.Remaining = bucket.Quota.Sub(bucket.Used)
			account.Buckets[i] = bucket
			break
		}
	}

	account.UpdatedAt = time.Now()
	bm.accounts.Store(subscriberID, *account)

	return nil
}

// CreateAccount creates a new balance account
func (bm *BalanceManager) CreateAccount(ctx context.Context, account *BalanceAccount) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	if account.AccountID == "" {
		account.AccountID = uuid.New().String()
	}

	account.CreatedAt = time.Now()
	account.UpdatedAt = time.Now()

	bm.accounts.Store(account.SubscriberID, *account)

	log.Printf("Created account %s for subscriber %s", account.AccountID, account.SubscriberID)

	return nil
}
