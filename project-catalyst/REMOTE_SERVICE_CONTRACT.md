# Remote Service Contract

This document defines the interface for **Remote USSD Services**.
When a service is configured with `Type: "remote"` in the SDP, the Interactive Gateway will proxy USSD events to the configured `TargetURL` using the JSON format defined below.

## 1. Request Format (Gateway -> Remote Service)

The Gateway sends an HTTP `POST` request with the following JSON body.

### Headers
- `Content-Type: application/json`

### Body Schema
| Field | Type | Description |
| :--- | :--- | :--- |
| `sessionId` | `string` | Unique identifier for the USSD session (provided by Telco). |
| `msisdn` | `string` | The subscriber's phone number (MSISDN). |
| `serviceCode` | `string` | The USSD shortcode dialed (e.g., `*44004#`). |
| `input` | `string` | The input text from the user. Empty (`""`) for the initial dial. |
| `operator` | `string` | (Optional) The detected Mobile Network Operator (e.g., `MTN`). |

### Example Payload
```json
{
  "sessionId": "12345678-abcd-9012-efgh-345678901234",
  "msisdn": "+2348030000000",
  "serviceCode": "*44004#",
  "input": "", 
  "operator": "MTN"
}
```

---

## 2. Response Format (Remote Service -> Gateway)

The Remote Service **MUST** respond with the following JSON structure. If the structure is invalid, the Gateway will treat it as a system error and end the session.

### Body Schema
| Field | Type | Description |
| :--- | :--- | :--- |
| `message` | `string` | The text to display to the user on their phone. |
| `action` | `string` | The session action. Must be `PROMPT` (to wait for input) or `END` (to terminate). |
| `sessionId` | `string` | **Must** match the `sessionId` received in the request. |

### Example: Menu (PROMPT)
```json
{
  "message": "Welcome to Bank 123:\n1. Check Balance\n2. Transfer",
  "action": "PROMPT",
  "sessionId": "12345678-abcd-9012-efgh-345678901234"
}
```

### Example: Final Message (END)
```json
{
  "message": "Your transfer was successful. Goodbye!",
  "action": "END",
  "sessionId": "12345678-abcd-9012-efgh-345678901234"
}
```

---

## 3. Integration Guidelines

### Timeout
The Gateway enforces a robust timeout (typically **5 or 10 seconds**) on upstream requests. Remote services must respond within this window.

### Error Handling
- **Non-200 Status:** If the remote service returns a non-200 HTTP status (e.g., 500, 404), the Gateway will display a generic "Service Not Available" message to the user and end the session.
- **Invalid JSON:** Malformed JSON responses will result in a generic error.

### Security
- **HTTPS:** Production endpoints should always use HTTPS.
- **Whitelist:** Ensure your firewall allows traffic from the Gateway's IP addresses.
