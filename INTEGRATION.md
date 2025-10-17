# UCaaS Integration Guide

This guide explains how to integrate the SMSC Firewall with your existing Unified Communications Hub.

## Integration Architecture

```
[SMPP Clients] → [SMSC Firewall] → [Your SMSC Gateway] → [Carriers]
                       ↓
                 [Dashboard/API]
```

## Integration Methods

### 1. HTTP/REST API Integration (Recommended)

This is the simplest integration method. Your SMSC forwards messages to the firewall API for inspection.

#### In Your SMSC Gateway (GoLang Example)

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
    "time"
)

type FirewallRequest struct {
    SourceAddr  string                 `json:"source_addr"`
    DestAddr    string                 `json:"dest_addr"`
    MessageText string                 `json:"message_text"`
    Protocol    string                 `json:"protocol"`
    PartnerID   uint                   `json:"partner_id"`
    SessionID   string                 `json:"session_id"`
    Metadata    map[string]interface{} `json:"metadata"`
}

type FirewallResponse struct {
    Allowed       bool   `json:"allowed"`
    Action        string `json:"action"`
    RuleMatched   string `json:"rule_matched"`
    ThreatLevel   string `json:"threat_level"`
    Reason        string `json:"reason"`
    ProcessTimeMs int64  `json:"process_time_ms"`
}

func checkFirewall(source, dest, text, protocol string, partnerID uint) (*FirewallResponse, error) {
    req := FirewallRequest{
        SourceAddr:  source,
        DestAddr:    dest,
        MessageText: text,
        Protocol:    protocol,
        PartnerID:   partnerID,
        SessionID:   generateSessionID(),
        Metadata:    make(map[string]interface{}),
    }

    jsonData, _ := json.Marshal(req)
    
    client := &http.Client{Timeout: 5 * time.Second}
    resp, err := client.Post(
        "http://localhost:8080/api/v1/process",
        "application/json",
        bytes.NewBuffer(jsonData),
    )
    
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result FirewallResponse
    json.NewDecoder(resp.Body).Decode(&result)
    
    return &result, nil
}

// In your message handler
func HandleSMPPSubmitSM(pdu *smpp.SubmitSM) {
    // Check firewall
    result, err := checkFirewall(
        pdu.SourceAddr,
        pdu.DestAddr,
        pdu.ShortMessage,
        "SMPP",
        getPartnerID(),
    )
    
    if err != nil {
        // Handle firewall error - decide whether to allow or block
        log.Printf("Firewall check failed: %v", err)
        // Option 1: Block on error (secure)
        sendSubmitSMResp(pdu, smpp.ESME_RSUBMITFAIL)
        return
        // Option 2: Allow on error (less secure but prevents downtime)
    }
    
    if !result.Allowed {
        log.Printf("Message blocked: %s", result.Reason)
        sendSubmitSMResp(pdu, smpp.ESME_RSUBMITFAIL)
        return
    }
    
    // Message allowed, forward to carrier
    forwardToCarrier(pdu)
}
```

### 2. Direct Library Integration

Import the firewall package directly into your Go SMSC:

```go
import (
    "your-smsc/smsc-firewall/firewall"
    "github.com/go-redis/redis/v8"
    "gorm.io/gorm"
)

var firewallEngine *firewall.FirewallEngine

func initFirewall(db *gorm.DB, redisClient *redis.Client) {
    firewallEngine = firewall.NewFirewallEngine(db, redisClient, logger)
}

func processSMSMessage(source, dest, text string) bool {
    msg := &firewall.Message{
        SourceAddr:  source,
        DestAddr:    dest,
        MessageText: text,
        Protocol:    "SMPP",
        Timestamp:   time.Now(),
    }
    
    result, err := firewallEngine.ProcessMessage(msg)
    if err != nil {
        return false
    }
    
    return result.Allowed
}
```

### 3. Middleware Integration

Use the firewall as middleware in your SMSC request pipeline:

```go
func SMSCMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        var msg MessageRequest
        json.NewDecoder(r.Body).Decode(&msg)
        
        // Check firewall
        if !checkWithFirewall(msg) {
            http.Error(w, "Message blocked by firewall", http.StatusForbidden)
            return
        }
        
        next.ServeHTTP(w, r)
    })
}
```

## Integration with Your Existing SMSC

### Modifying Your SMSC Gateway

Based on your PAiCore-based SMSC, here's where to add the firewall checks:

#### 1. In the SMPP Server (receiving messages from clients)

```go
// In your smpp_server.go or similar file
func (s *SMPPServer) handleSubmitSM(conn *Connection, pdu *smpp.SubmitSM) {
    // Add firewall check HERE before processing
    allowed, reason := checkFirewall(pdu)
    if !allowed {
        conn.SendPDU(smpp.NewSubmitSMResp(pdu.Sequence, smpp.ESME_RSUBMITFAIL))
        logBlockedMessage(pdu, reason)
        return
    }
    
    // Continue with normal processing
    s.processSMPPMessage(pdu)
}
```

#### 2. In the HTTP API Handler

```go
// In your api/handlers/sms.go or similar
func (h *SMSHandler) SendSMS(c *gin.Context) {
    var req SendSMSRequest
    c.BindJSON(&req)
    
    // Add firewall check HERE
    result := checkFirewall(req.Source, req.Dest, req.Message)
    if !result.Allowed {
        c.JSON(http.StatusForbidden, gin.H{
            "error": result.Reason,
            "action": result.Action,
        })
        return
    }
    
    // Continue processing
    h.processMessage(req)
}
```

#### 3. In the Omnichannel Connector (XMPP/OTT)

```go
// In your omnichannel_connector.go
func (oc *OmnichannelConnector) handleWebhook(evt WebhookEvent) error {
    allowed, reason := checkFirewall(evt.Sender, evt.Recipient, evt.Payload)
    if !allowed {
        oc.logger.Warnw("blocked", "channel", evt.Channel, "sender", evt.Sender, "reason", reason)
        return fmt.Errorf("blocked by firewall: %s", reason)
    }

    // Continue with omnichannel routing and fallback logic
    return oc.route(evt)
}
```

## Configuration

### 1. Update Your SMSC Config

Add firewall settings to your SMSC configuration:

```yaml
# config.yaml
firewall:
  enabled: true
  url: "http://localhost:8080/api/v1/process"
  timeout: 5s
  fail_mode: "block"  # block or allow - what to do if firewall is down
  api_key: "your-api-key"
  retry_attempts: 2
```

### 2. Update Firewall Config

Configure the firewall to recognize your SMSC:

```yaml
# firewall config.yaml
smsc:
  gateway_url: "http://your-smsc:8081"
  api_key: "your-smsc-api-key"
  enable_callback: true
  callback_url: "http://localhost:8080/api/v1/callback"
```

## Testing Integration

### 1. Unit Testing

```go
func TestFirewallIntegration(t *testing.T) {
    // Test allowed message
    result := checkFirewall("+1234567890", "+0987654321", "Hello", "SMPP", 1)
    assert.True(t, result.Allowed)
    
    // Test blocked message (spam)
    result = checkFirewall("+1234567890", "+0987654321", "FREE MONEY CLICK HERE", "SMPP", 1)
    assert.False(t, result.Allowed)
}
```

### 2. Integration Testing

```bash
# Send test message through your SMSC
curl -X POST http://localhost:8081/api/v1/send \
  -H "Content-Type: application/json" \
  -d '{
    "source": "+1234567890",
    "dest": "+0987654321",
    "message": "Test message"
  }'

# Check firewall logs
curl http://localhost:8080/api/v1/logs | jq
```

### 3. Load Testing

```bash
# Use your existing load testing tools
# Ensure firewall can handle your TPS requirements
```

## Performance Considerations

### 1. Caching

The firewall uses Redis for caching. Ensure Redis is tuned:

```bash
# redis.conf
maxmemory 2gb
maxmemory-policy allkeys-lru
```

### 2. Database Connection Pool

```yaml
database:
  max_conns: 200
  min_conns: 20
```

### 3. Timeout Configuration

Set appropriate timeouts to prevent blocking:

```go
client := &http.Client{
    Timeout: 3 * time.Second,  // Adjust based on requirements
}
```

## Error Handling

### Firewall Unavailable

```go
result, err := checkFirewall(msg)
if err != nil {
    // Log error
    log.Error("Firewall unavailable:", err)
    
    // Choose fail mode:
    if config.FirewallFailMode == "block" {
        return false  // Block message
    } else {
        return true   // Allow message (less secure)
    }
}
```

### Timeout Handling

```go
client := &http.Client{
    Timeout: 5 * time.Second,
}

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

req = req.WithContext(ctx)
```

## Monitoring Integration

### 1. Add Firewall Metrics to Your Dashboard

```go
// Expose firewall metrics in your SMSC
firewall_checks_total
firewall_blocks_total
firewall_latency_seconds
```

### 2. Alerting

Set up alerts for:
- High block rate (potential attack)
- Firewall errors
- High latency
- Fraud alerts

## Rollback Plan

If issues occur:

```yaml
# Disable firewall temporarily
firewall:
  enabled: false
```

Or use bypass mode:

```go
if config.FirewallBypass {
    return true  // Skip firewall check
}
```

## Common Issues

### Issue: High Latency

**Solution**: Increase firewall instances, optimize database queries, tune Redis

### Issue: False Positives

**Solution**: Adjust rule priorities, add whitelist entries, tune fraud detection thresholds

### Issue: Firewall Crashes

**Solution**: Check logs, ensure adequate resources, enable automatic restart

## Support

For integration support:
- Check logs: `/var/log/smsc-firewall/`
- API documentation: `http://localhost:8080/api/docs`
- Health check: `http://localhost:8080/health`
