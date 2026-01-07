#!/usr/bin/env python3
"""Add OCS refund endpoint"""

import re

with open('services/ocs/balance_manager.go', 'r', encoding='utf-8') as f:
    content = f.read()

# Add Refund method if Credit method exists
if 'func (bm *BalanceManager) Credit(' in content:
    # Find the end of the Credit method
    refund_method = '''
// Refund credits the account balance (wrapper around Credit for clarity)
func (bm *BalanceManager) Refund(ctx context.Context, subscriberID string, amount float64, reason string) (float64, error) {
	// Call Credit method
	newBalance, err := bm.Credit(ctx, subscriberID, amount)
	if err != nil {
		return 0, err
	}
	
	// Log refund for audit trail
	bm.logger.Info("refund processed",
		"subscriber_id", subscriberID,
		"amount", amount,
		"reason", reason,
		"new_balance", newBalance)
	
	return newBalance, nil
}
'''
    
    # Insert after Credit method
    content = re.sub(r'(func \(bm \*BalanceManager\) Credit\(.*?\n\})\n', r'\1\n' + refund_method + '\n', content, count=1, flags=re.DOTALL)
    
    with open('services/ocs/balance_manager.go', 'w', encoding='utf-8') as f:
        f.write(content)
    
    print("✓ Added Refund method to BalanceManager")
else:
    print("⚠ Credit method not found, skipping BalanceManager update")

# Now add HTTP endpoint to main.go
with open('services/ocs/main.go', 'r', encoding='utf-8') as f:
    ocs_content = f.read()

# Find where routes are registered (look for .POST or router setup)
refund_endpoint = '''
	// Refund endpoint
	router.POST("/api/v1/ocs/refund", func(c *gin.Context) {
		var req struct {
			SubscriberID string  `json:"subscriber_id" binding:"required"`
			Amount       float64 `json:"amount" binding:"required,gt=0"`
			Currency     string  `json:"currency"`
			Reason       string  `json:"reason"`
			MessageID    string  `json:"message_id"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}
		
		// Process refund
		newBalance, err := service.balanceManager.Refund(c.Request.Context(), req.SubscriberID, req.Amount, req.Reason)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "refund failed", "details": err.Error()})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{
			"status":      "refunded",
			"amount":      req.Amount,
			"new_balance": newBalance,
			"subscriber_id": req.SubscriberID,
		})
	})
'''

# Try to find router.POST pattern
if 'router.POST(' in ocs_content:
    # Insert after the last POST route
    last_post = None
    for match in re.finditer(r'router\.POST\([^)]+\),[^}]+\}\)', ocs_content):
        last_post = match.end()
    
    if last_post:
        ocs_content = ocs_content[:last_post] + '\n' + refund_endpoint + ocs_content[last_post:]
        with open('services/ocs/main.go', 'w', encoding='utf-8') as f:
            f.write(ocs_content)
        print("✓ Added refund endpoint to OCS main.go")
    else:
        print("⚠ Could not find POST routes in main.go")
else:
    print("⚠ Gin router setup not found in expected format")

print("\n✓ OCS refund implementation complete")
