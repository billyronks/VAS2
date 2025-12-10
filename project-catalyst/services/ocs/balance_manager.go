package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/project-catalyst/pkg/database/yugabyte"
	"github.com/shopspring/decimal"
)

// BalanceManager handles all balance-related operations
type BalanceManager struct {
	config *Config
	client *yugabyte.Client
	mu     sync.RWMutex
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

func NewBalanceManager(config *Config, client *yugabyte.Client) (*BalanceManager, error) {
	bm := &BalanceManager{
		config: config,
		client: client,
	}

	// Initialize schema if needed (simplified for this task)
	// In production, use proper migrations
	ctx := context.Background()
	_ = bm.client.Exec(ctx, "default", yugabyte.TierPro, `
		CREATE TABLE IF NOT EXISTS balance_accounts (
			subscriber_id TEXT PRIMARY KEY,
			account_id TEXT,
			account_type TEXT,
			main_balance DECIMAL,
			bonus_balance DECIMAL,
			promotional_balance DECIMAL,
			currency TEXT,
			status TEXT,
			expiry_date TIMESTAMP,
			created_at TIMESTAMP,
			updated_at TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS balance_buckets (
			bucket_id TEXT PRIMARY KEY,
			subscriber_id TEXT,
			bucket_type TEXT,
			quota DECIMAL,
			used DECIMAL,
			remaining DECIMAL,
			unit TEXT,
			expiry_date TIMESTAMP,
			priority INT
		);
		CREATE TABLE IF NOT EXISTS reservations (
			reservation_id TEXT PRIMARY KEY,
			account_id TEXT,
			subscriber_id TEXT,
			amount DECIMAL,
			reserved_at TIMESTAMP,
			expires_at TIMESTAMP,
			status TEXT
		);
	`)

	log.Println("Balance Manager initialized successfully")
	return bm, nil
}

// initializeTestAccounts removed in favor of DB persistence

// GetBalance retrieves the balance for a subscriber
func (bm *BalanceManager) GetBalance(ctx context.Context, subscriberID string) (*BalanceAccount, error) {
	rows, err := bm.client.Query(ctx, "default", yugabyte.TierPro, `
		SELECT account_id, subscriber_id, account_type, main_balance, bonus_balance, promotional_balance, currency, status, expiry_date 
		FROM balance_accounts WHERE subscriber_id = $1
	`, subscriberID)
	if err != nil {
		return nil, fmt.Errorf("failed to query balance: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, fmt.Errorf("account not found for subscriber %s", subscriberID)
	}

	var acc BalanceAccount
	if err := rows.Scan(&acc.AccountID, &acc.SubscriberID, &acc.AccountType, &acc.MainBalance, &acc.BonusBalance, &acc.PromotionalBalance, &acc.Currency, &acc.Status, &acc.ExpiryDate); err != nil {
		return nil, fmt.Errorf("failed to scan balance: %w", err)
	}

	return &acc, nil
}

// ListAccounts retrieves a list of balance accounts with pagination
func (bm *BalanceManager) ListAccounts(ctx context.Context, limit, offset int) ([]*BalanceAccount, error) {
	rows, err := bm.client.Query(ctx, "default", yugabyte.TierPro, `
		SELECT account_id, subscriber_id, account_type, main_balance, bonus_balance, promotional_balance, currency, status, expiry_date 
		FROM balance_accounts 
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list accounts: %w", err)
	}
	defer rows.Close()

	var accounts []*BalanceAccount
	for rows.Next() {
		var acc BalanceAccount
		if err := rows.Scan(&acc.AccountID, &acc.SubscriberID, &acc.AccountType, &acc.MainBalance, &acc.BonusBalance, &acc.PromotionalBalance, &acc.Currency, &acc.Status, &acc.ExpiryDate); err != nil {
			return nil, fmt.Errorf("failed to scan account: %w", err)
		}
		accounts = append(accounts, &acc)
	}

	return accounts, nil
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
	return bm.client.Transaction(ctx, "default", yugabyte.TierPro, func(tx pgx.Tx) error {
		// Get current balance
		var mainBal, bonusBal, promoBal decimal.Decimal
		var accType string
		err := tx.QueryRow(ctx, `SELECT main_balance, bonus_balance, promotional_balance, account_type FROM balance_accounts WHERE subscriber_id = $1 FOR UPDATE`, subscriberID).Scan(&mainBal, &bonusBal, &promoBal, &accType)
		if err != nil {
			return fmt.Errorf("failed to get balance: %w", err)
		}

		remaining := amount

		// 1. Deduct from promotional
		if promoBal.GreaterThan(decimal.Zero) {
			if promoBal.GreaterThanOrEqual(remaining) {
				promoBal = promoBal.Sub(remaining)
				remaining = decimal.Zero
			} else {
				remaining = remaining.Sub(promoBal)
				promoBal = decimal.Zero
			}
		}

		// 2. Deduct from bonus
		if remaining.GreaterThan(decimal.Zero) && bonusBal.GreaterThan(decimal.Zero) {
			if bonusBal.GreaterThanOrEqual(remaining) {
				bonusBal = bonusBal.Sub(remaining)
				remaining = decimal.Zero
			} else {
				remaining = remaining.Sub(bonusBal)
				bonusBal = decimal.Zero
			}
		}

		// 3. Deduct from main
		if remaining.GreaterThan(decimal.Zero) {
			if mainBal.GreaterThanOrEqual(remaining) {
				mainBal = mainBal.Sub(remaining)
				remaining = decimal.Zero
			} else {
				if accType == string(AccountTypePrepaid) {
					return fmt.Errorf("insufficient balance")
				}
				mainBal = mainBal.Sub(remaining)
			}
		}

		// Update balance
		_, err = tx.Exec(ctx, `UPDATE balance_accounts SET main_balance=$1, bonus_balance=$2, promotional_balance=$3, updated_at=NOW() WHERE subscriber_id=$4`, mainBal, bonusBal, promoBal, subscriberID)
		return err
	})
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

	err = bm.client.Exec(ctx, "default", yugabyte.TierPro, `
		INSERT INTO reservations (reservation_id, account_id, subscriber_id, amount, reserved_at, expires_at, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, reservation.ReservationID, reservation.AccountID, reservation.SubscriberID, reservation.Amount, reservation.ReservedAt, reservation.ExpiresAt, reservation.Status)

	if err != nil {
		return nil, fmt.Errorf("failed to create reservation: %w", err)
	}

	log.Printf("Reserved %s for subscriber %s (reservation: %s)",
		amount, subscriberID, reservation.ReservationID)

	return reservation, nil
}

// ReleaseReservation releases a balance reservation
func (bm *BalanceManager) ReleaseReservation(ctx context.Context, reservationID string, usedAmount decimal.Decimal) error {
	// Get reservation
	var reservation BalanceReservation
	rows, err := bm.client.Query(ctx, "default", yugabyte.TierPro, `SELECT subscriber_id, amount FROM reservations WHERE reservation_id = $1`, reservationID)
	if err != nil {
		return fmt.Errorf("failed to query reservation: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return fmt.Errorf("reservation %s not found", reservationID)
	}

	if err := rows.Scan(&reservation.SubscriberID, &reservation.Amount); err != nil {
		return fmt.Errorf("failed to scan reservation: %w", err)
	}

	// Deduct the used amount
	if usedAmount.GreaterThan(decimal.Zero) {
		if err := bm.DeductBalance(ctx, reservation.SubscriberID, usedAmount); err != nil {
			return err
		}
	}

	// Remove reservation
	_ = bm.client.Exec(ctx, "default", yugabyte.TierPro, `DELETE FROM reservations WHERE reservation_id = $1`, reservationID)

	log.Printf("Released reservation %s, deducted %s", reservationID, usedAmount)

	return nil
}

// TopUp adds balance to subscriber's account, creating it if it doesn't exist
func (bm *BalanceManager) TopUp(ctx context.Context, subscriberID string, amount decimal.Decimal, transactionType string) error {
	return bm.client.Transaction(ctx, "default", yugabyte.TierPro, func(tx pgx.Tx) error {
		// Determine which column to update
		column := "main_balance"
		switch transactionType {
		case "main":
			column = "main_balance"
		case "bonus":
			column = "bonus_balance"
		case "promotional":
			column = "promotional_balance"
		default:
			column = "main_balance"
		}

		// Use Upsert (Insert on Conflict) to handle both new and existing accounts
		// We need to provide default values for other columns when creating a new account
		query := fmt.Sprintf(`
			INSERT INTO balance_accounts (subscriber_id, account_id, account_type, %s, currency, status, created_at, updated_at, main_balance, bonus_balance, promotional_balance)
			VALUES ($1, $2, 'prepaid', $3, 'USD', 'active', NOW(), NOW(), 0, 0, 0)
			ON CONFLICT (subscriber_id) 
			DO UPDATE SET %s = balance_accounts.%s + $3, updated_at = NOW()
		`, column, column, column)

		// Note: We're passing amount ($3) twice in the values clause if column is main_balance, 
		// but the query construction above is a bit tricky with dynamic columns.
		// Let's simplify: always insert with 0s, then update. 
		// Actually, Yugabyte/Postgres ON CONFLICT is atomic.
		
		// Correct approach for dynamic column:
		// The VALUES part needs to put 'amount' in the correct column.
		// Since we default others to 0, we can just construct the query carefully.
		
		var mainVal, bonusVal, promoVal decimal.Decimal
		switch column {
		case "main_balance":
			mainVal = amount
		case "bonus_balance":
			bonusVal = amount
		case "promotional_balance":
			promoVal = amount
		}

		accountID := uuid.New().String()

		query = fmt.Sprintf(`
			INSERT INTO balance_accounts (subscriber_id, account_id, account_type, main_balance, bonus_balance, promotional_balance, currency, status, created_at, updated_at, expiry_date)
			VALUES ($1, $2, 'prepaid', $3, $4, $5, 'USD', 'active', NOW(), NOW(), NOW() + INTERVAL '1 year')
			ON CONFLICT (subscriber_id) 
			DO UPDATE SET %s = balance_accounts.%s + $6, updated_at = NOW()
		`, column, column)

		// Args: 1:subID, 2:accID, 3:main, 4:bonus, 5:promo, 6:amount (for update)
		_, err := tx.Exec(ctx, query, subscriberID, accountID, mainVal, bonusVal, promoVal, amount)
		if err != nil {
			return fmt.Errorf("failed to top up balance: %w", err)
		}
		return nil
	})
}

// TransferBalance transfers balance between subscribers
func (bm *BalanceManager) TransferBalance(ctx context.Context, fromSubscriberID, toSubscriberID string, amount decimal.Decimal) error {
	return bm.client.Transaction(ctx, "default", yugabyte.TierPro, func(tx pgx.Tx) error {
		// 1. Deduct from source (main balance only for transfer)
		var mainBal decimal.Decimal
		err := tx.QueryRow(ctx, `SELECT main_balance FROM balance_accounts WHERE subscriber_id = $1 FOR UPDATE`, fromSubscriberID).Scan(&mainBal)
		if err != nil {
			return fmt.Errorf("failed to get source balance: %w", err)
		}

		if mainBal.LessThan(amount) {
			return fmt.Errorf("insufficient balance for transfer")
		}

		_, err = tx.Exec(ctx, `UPDATE balance_accounts SET main_balance = main_balance - $1, updated_at = NOW() WHERE subscriber_id = $2`, amount, fromSubscriberID)
		if err != nil {
			return fmt.Errorf("failed to deduct from source: %w", err)
		}

		// 2. Add to destination
		_, err = tx.Exec(ctx, `UPDATE balance_accounts SET main_balance = main_balance + $1, updated_at = NOW() WHERE subscriber_id = $2`, amount, toSubscriberID)
		if err != nil {
			return fmt.Errorf("failed to add to destination: %w", err)
		}

		return nil
	})
}

// UpdateBucket updates usage in a balance bucket
func (bm *BalanceManager) UpdateBucket(ctx context.Context, subscriberID string, bucketType BucketType, usedAmount decimal.Decimal) error {
	// This requires a more complex update or a separate table for buckets.
	// Assuming balance_buckets table exists as per schema init.
	return bm.client.Transaction(ctx, "default", yugabyte.TierPro, func(tx pgx.Tx) error {
		// Find matching bucket
		var bucketID string
		var quota, used decimal.Decimal

		// Simple query to find first bucket of type
		err := tx.QueryRow(ctx, `SELECT bucket_id, quota, used FROM balance_buckets WHERE subscriber_id = $1 AND bucket_type = $2 FOR UPDATE`, subscriberID, bucketType).Scan(&bucketID, &quota, &used)
		if err != nil {
			if err == pgx.ErrNoRows {
				return fmt.Errorf("bucket not found")
			}
			return fmt.Errorf("failed to get bucket: %w", err)
		}

		newUsed := used.Add(usedAmount)
		remaining := quota.Sub(newUsed)

		_, err = tx.Exec(ctx, `UPDATE balance_buckets SET used = $1, remaining = $2 WHERE bucket_id = $3`, newUsed, remaining, bucketID)
		if err != nil {
			return fmt.Errorf("failed to update bucket: %w", err)
		}

		return nil
	})
}

// CreateAccount creates a new balance account
func (bm *BalanceManager) CreateAccount(ctx context.Context, account *BalanceAccount) error {
	if account.AccountID == "" {
		account.AccountID = uuid.New().String()
	}

	account.CreatedAt = time.Now()
	account.UpdatedAt = time.Now()

	err := bm.client.Exec(ctx, "default", yugabyte.TierPro, `
		INSERT INTO balance_accounts (subscriber_id, account_id, account_type, main_balance, bonus_balance, promotional_balance, currency, status, expiry_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, account.SubscriberID, account.AccountID, account.AccountType, account.MainBalance, account.BonusBalance, account.PromotionalBalance, account.Currency, account.Status, account.ExpiryDate, account.CreatedAt, account.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}

	log.Printf("Created account %s for subscriber %s", account.AccountID, account.SubscriberID)

	return nil
}
