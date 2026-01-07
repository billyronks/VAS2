#!/usr/bin/env python3
"""Add admin pricing configuration and telco detection to messaging-hub"""

import re

with open('services/messaging-hub/main.go', 'r', encoding='utf-8') as f:
    content = f.read()

# 1. Add telco detection function before main()
telco_function = '''
// Telco detection from Nigerian phone prefixes
func detectTelco(phone string) string {
	prefixes := map[string][]string{
		"MTN":     {"0803", "0806", "0810", "0813", "0814", "0816", "0903", "0906"},
		"Airtel":  {"0802", "0808", "0812", "0901", "0902", "0907", "0912"},
		"Glo":     {"0805", "0807", "0811", "0815", "0905"},
		"9mobile": {"0809", "0817", "0818", "0908", "0909"},
	}
	
	// Clean phone number
	cleanPhone := strings.TrimPrefix(phone, "+234")
	if !strings.HasPrefix(cleanPhone, "0") {
		cleanPhone = "0" + cleanPhone
	}
	
	// Match prefix
	for telco, prefixList := range prefixes {
		for _, prefix := range prefixList {
			if strings.HasPrefix(cleanPhone, prefix) {
				return telco
			}
		}
	}
	return "default"
}

'''

# Insert before func main()
content = re.sub(r'(func main\(\) \{)', telco_function + r'\1', content, count=1)

# 2. Update pricing lookup to use telco detection
old_pricing = r'''	// Get pricing from Redis or use default
	priceKey := fmt\.Sprintf\("pricing:sms:default:%s", req\.MessageType\)'''

new_pricing = '''	// Get pricing from Redis with telco detection
	telco := detectTelco(req.To)
	priceKey := fmt.Sprintf("pricing:sms:%s:%s", telco, req.MessageType)'''

content = re.sub(old_pricing, new_pricing, content, count=1)

# 3. Add pricing configuration API after DND endpoints
pricing_api = '''
	// Pricing Configuration API
	apiMux.HandleFunc("/api/v1/pricing/sms", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Get all pricing
			keys, _ := rawRedisClient.Keys(r.Context(), "pricing:sms:*").Result()
			pricing := make(map[string]map[string]float64)
			for _, key := range keys {
				parts := strings.Split(key, ":")
				if len(parts) == 4 {
					telco := parts[2]
					msgType := parts[3]
					priceStr, _ := rawRedisClient.Get(r.Context(), key).Result()
					var price float64
					fmt.Sscanf(priceStr, "%f", &price)
					if pricing[telco] == nil {
						pricing[telco] = make(map[string]float64)
					}
					pricing[telco][msgType] = price
				}
			}
			respondJSON(w, pricing)
			return
		}
		
		if r.Method == http.MethodPost {
			var req struct {
				Telco       string  `json:"telco"`
				MessageType string  `json:"message_type"`
				Price       float64 `json:"price"`
				Currency    string  `json:"currency"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			
			// Validate
			if req.Telco == "" || req.MessageType == "" || req.Price <= 0 {
				http.Error(w, "Invalid pricing config", http.StatusBadRequest)
				return
			}
			
			// Store in Redis
			key := fmt.Sprintf("pricing:sms:%s:%s", req.Telco, req.MessageType)
			rawRedisClient.Set(r.Context(), key, fmt.Sprintf("%.2f", req.Price), 0)
			
			respondJSON(w, map[string]string{
				"status": "updated",
				"key":    key,
			})
			return
		}
	})
'''

# Insert before "Mount authenticated handler" comment
insert_point = r'(\t// Mount authenticated handler.*?\n)'
content = re.sub(insert_point, pricing_api + r'\n\1', content, count=1)

# 4. Add strings import if not present
if 'import (' in content and'"strings"' not in content:
    content = re.sub(r'(import \(\n)', r'\1\t"strings"\n', content, count=1)

with open('services/messaging-hub/main.go', 'w', encoding='utf-8') as f:
    f.write(content)

print("✓ Added pricing configuration API and telco detection to messaging-hub")
