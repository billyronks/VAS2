package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestE2EFlow(t *testing.T) {
	// Start Mock WhatsApp Server on host
	mockServer := NewMockWhatsAppServer()
	if err := mockServer.Start(":8090"); err != nil {
		t.Fatalf("Failed to start mock server: %v", err)
	}

	// Wait for services to be ready
	// In a real scenario, we might want to use a helper to wait for health checks
	time.Sleep(10 * time.Second)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Test Messaging Hub
	t.Run("MessagingHub_SendWhatsApp", func(t *testing.T) {
		payload := map[string]string{
			"to":   "1234567890",
			"text": "Hello from E2E",
		}
		data, _ := json.Marshal(payload)

		resp, err := client.Post("http://localhost:8085/api/v1/messages", "application/json", bytes.NewBuffer(data))
		if err != nil {
			t.Fatalf("Failed to send request: %v", err)
		}
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify mock received it
		// Since mock runs on host and messaging-hub in docker calls host.docker.internal:8090,
		// it should reach our mock server.
		// However, verifying it might require a small delay.
		time.Sleep(1 * time.Second)

		msgs := mockServer.GetMessages()
		assert.NotEmpty(t, msgs, "Mock server should have received a message")
	})
}
