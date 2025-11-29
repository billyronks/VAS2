package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

// MockWhatsAppServer simulates WhatsApp API
type MockWhatsAppServer struct {
	server   *httptest.Server
	mu       sync.Mutex
	messages []map[string]interface{}
}

func NewMockWhatsAppServer() *MockWhatsAppServer {
	m := &MockWhatsAppServer{
		messages: make([]map[string]interface{}, 0),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", m.handleRequest)

	// Start on a specific port if possible, but httptest chooses random.
	// We need to match what docker-compose expects (8090).
	// So we can't use httptest.NewServer directly if we want a fixed port.
	// But for local testing, we can use a fixed port.

	return m
}

func (m *MockWhatsAppServer) Start(addr string) error {
	server := &http.Server{
		Addr:              addr,
		Handler:           http.HandlerFunc(m.handleRequest),
		ReadHeaderTimeout: 5 * time.Second, // Fix G112
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Mock server error: %v\n", err)
		}
	}()
	return nil
}

func (m *MockWhatsAppServer) handleRequest(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Log request
	var body map[string]interface{}
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			// Fix G104: Handle error
			fmt.Printf("Failed to decode body: %v\n", err)
		}
	}
	m.messages = append(m.messages, body)

	// Respond success
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"messaging_product": "whatsapp",
		"messages": []map[string]interface{}{
			{"id": "wamid.test"},
		},
	}); err != nil {
		// Fix G104: Handle error
		fmt.Printf("Failed to encode response: %v\n", err)
	}
}

func (m *MockWhatsAppServer) GetMessages() []map[string]interface{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.messages
}
