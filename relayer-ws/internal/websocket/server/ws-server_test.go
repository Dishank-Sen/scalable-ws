package server

import (
	"testing"
	"github.com/gorilla/websocket"
	"time"
	"log"
)

func TestWebSocketConnection(t *testing.T) {
    // Connect to the running server
    wsURL := "ws://localhost:3000/api/v1/joinRoom?roomId=testRoom"
    conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
    if err != nil {
        t.Fatalf("WebSocket dial failed: %v", err)
    }
    defer conn.Close()

    // Send a message
    msg := "Hello from test client"
    err = conn.WriteMessage(websocket.TextMessage, []byte(msg))
    if err != nil {
        t.Fatalf("WriteMessage failed: %v", err)
    }

    // Wait and read a message (broadcast or echo)
    conn.SetReadDeadline(time.Now().Add(2 * time.Second))
    _, recvMsg, err := conn.ReadMessage()
    if err != nil {
        t.Fatalf("ReadMessage failed: %v", err)
    }

    log.Println("Received:", string(recvMsg))
}