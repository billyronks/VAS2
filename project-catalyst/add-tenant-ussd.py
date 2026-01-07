#!/usr/bin/env python3
"""Add tenant USSD URL configuration to interactive-gateway"""

import re

with open('services/interactive-gateway/main.go', 'r', encoding='utf-8') as f:
    content = f.read()

# Add tenant USSD configuration API after services endpoint
tenant_config_api = '''
	// Tenant USSD Configuration API
	tmux.Handle("/api/v1/tenants/", authValidator.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) < 6 || parts[5] != "ussd-config" {
			http.NotFound(w, r)
			return
		}
		
		tenantID := parts[4]
		
		if r.Method == http.MethodGet {
			// Get config
			configKey := fmt.Sprintf("tenant:%s:ussd:config", tenantID)
			config, _ := redisClient.HGetAll(r.Context(), configKey).Result()
			
			enabled := config["enabled"] == "true"
			respondJSON(w, map[string]interface{}{
				"tenant_id":    tenantID,
				"external_url": config["external_url"],
				"enabled":      enabled,
			})
			return
		}
		
		if r.Method == http.MethodPost {
			var req struct {
				ExternalURL string `json:"external_url"`
				Enabled     bool   `json:"enabled"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			
			// Validate URL (must be HTTPS)
			if req.ExternalURL != "" {
				if !strings.HasPrefix(req.ExternalURL, "https://") && !strings.HasPrefix(req.ExternalURL, "http://localhost") {
					http.Error(w, "external_url must use HTTPS", http.StatusBadRequest)
					return
				}
			}
			
			// Store config
			configKey := fmt.Sprintf("tenant:%s:ussd:config", tenantID)
			redisClient.HSet(r.Context(), configKey, "external_url", req.ExternalURL)
			redisClient.HSet(r.Context(), configKey, "enabled", fmt.Sprintf("%t", req.Enabled))
			
			respondJSON(w, map[string]string{"status": "updated", "tenant_id": tenantID})
			return
		}
		
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})))
'''

# Insert before the health check setup 
insert_point = r'(\n\t// Setup health check.*?\n)'
if 'Setup health check' not in content:
    # Alternative: insert before tmux.ListenAndServe
    insert_point = r'(\n\tlog\.Printf\("Interactive Gateway.*?\n)'

content = re.sub(insert_point, tenant_config_api + r'\n\1', content, count=1, flags=re.DOTALL)

# Update USSD routing to check for external URL config
# Find the section where targetFlow.Type == "external" is checked
external_flow_pattern = r'(if targetFlow\.Type == "external" \{)'

external_url_check = r'''// Check for tenant-configured external URL first
		configKey := fmt.Sprintf("tenant:%s:ussd:config", serviceProfile.TenantID)
		config, _ := redisClient.HGetAll(r.Context(), configKey).Result()
		
		var targetURL string
		if config["enabled"] == "true" && config["external_url"] != "" {
			// Use tenant-configured URL
			targetURL = config["external_url"]
			logger.Info("using tenant external URL", "tenant_id", serviceProfile.TenantID, "url", targetURL)
		} else \1
			// Use flow-level target URL
			'''

content = re.sub(external_flow_pattern, external_url_check, content, count=1)

with open('services/interactive-gateway/main.go', 'w', encoding='utf-8') as f:
    f.write(content)

print("✓ Added tenant USSD configuration API to interactive-gateway")
