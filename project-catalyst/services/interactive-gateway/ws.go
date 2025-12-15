package main

import (
    "log"
    "net/http"
    "sync"
    "time"
    "encoding/json"

    "github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        return true // Allow all for now (simplicity)
    },
}

type wsClient struct {
    conn *websocket.Conn
    send chan []byte
}

type wsHub struct {
    clients    map[*wsClient]bool
    register   chan *wsClient
    unregister chan *wsClient
    broadcast  chan []byte
    sync.Mutex
}

var hub = &wsHub{
    clients:    make(map[*wsClient]bool),
    register:   make(chan *wsClient),
    unregister: make(chan *wsClient),
    broadcast:  make(chan []byte),
}

func (h *wsHub) run() {
    for {
        select {
        case client := <-h.register:
            h.Lock()
            h.clients[client] = true
            h.Unlock()
        case client := <-h.unregister:
            h.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.send)
            }
            h.Unlock()
        case message := <-h.broadcast:
            h.Lock()
            for client := range h.clients {
                select {
                case client.send <- message:
                default:
                    close(client.send)
                    delete(h.clients, client)
                }
            }
            h.Unlock()
        }
    }
}

func handleStatsWebSocket(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Println("upgrade error:", err)
        return
    }

    client := &wsClient{conn: conn, send: make(chan []byte, 256)}
    hub.register <- client

    // Write pump
    go func() {
        defer func() {
            hub.unregister <- client
            conn.Close()
        }()
        for {
            msg, ok := <-client.send
            if !ok {
                conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }
            if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
                return
            }
        }
    }()

    // Read pump (we don't expect messages, but need to handle close/pong)
    go func() {
        defer func() {
            hub.unregister <- client
            conn.Close()
        }()
        for {
            _, _, err := conn.ReadMessage()
            if err != nil {
                break
            }
        }
    }()
}

func broadcastStats(state *gatewayState) {
    ticker := time.NewTicker(1 * time.Second) // 1s Heartbeat
    defer ticker.Stop()

    for range ticker.C {
        flows := state.listFlows()
        sessions := state.listSessions()
        
        // Calculate mock TPS (Transactions Per Second) - varying sine wave for "aliveness"
        tps := (len(sessions) * 2) + int(time.Now().Unix()%10)
        
        stats := map[string]interface{}{
            "timestamp":       time.Now().UnixMilli(),
            "flows_count":     len(flows),
            "active_sessions": len(sessions),
            "tps":             tps, 
            "latency_ms":      12 + (time.Now().Unix() % 5), // Mock latency
        }
        
        msg, _ := json.Marshal(stats)
        hub.broadcast <- msg
    }
}
