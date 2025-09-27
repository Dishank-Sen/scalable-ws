package hub

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Socket struct {
	ID string
	Name   string
	Conn   *websocket.Conn
	RoomID string
}

type ChatMessage struct {
	Type    string `json:"type"`  // "chat", "join-room", "exit-room"
    RoomID  string `json:"roomId"`
    Sender  string `json:"sender"`
    Message string `json:"message"`
}

// Room holds all sockets in one room
type Room struct {
	ID      string
	Sockets map[string]*Socket // keyed by socket/ID
	mu      sync.RWMutex
}

// Hub manages all rooms
type Hub struct {
	Rooms map[string]*Room
	Conn *websocket.Conn
	mu    sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		Rooms: make(map[string]*Room),
	}
}

func (h *Hub) GetRoom(roomID string) *Room {
	h.mu.RLock()
	room, ok := h.Rooms[roomID]
	h.mu.RUnlock()
	if ok {
		return room
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	room = &Room{
		ID:      roomID,
		Sockets: make(map[string]*Socket),
	}
	h.Rooms[roomID] = room
	return room
}

func (r *Room) AddSocket(name string, conn *websocket.Conn) *Socket {
	s := &Socket{
		ID:     uuid.NewString(),
		Name:   name,
		Conn:   conn,
		RoomID: r.ID,
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Sockets[s.ID] = s
	return s
}

func (r *Room) RemoveSocket(s *Socket) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.Sockets, s.ID)
}

func (r *Room) Broadcast(senderID string, message []byte) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    for id, socket := range r.Sockets {
        if id == senderID {
            continue // skip sender if you don't want them to get their own message
        }

        err := socket.Conn.WriteMessage(websocket.TextMessage, message)
        if err != nil {
            // If sending fails, close the connection and remove the socket
            socket.Conn.Close()
            go r.RemoveSocket(socket)
        }
    }
}

func (h *Hub) BroadcastToRelayer(msg ChatMessage){
	if h.Conn == nil {
		log.Println("no relayer connection, skipping broadcast")
		return
	}
	data, err := json.Marshal(msg)
	if err != nil {
		log.Println("marshal error:", err)
		return
	}
	err = h.Conn.WriteMessage(websocket.TextMessage, data)
	if err != nil {
		log.Println("failed to send to relayer:", err)
	}
}

func (h *Hub) DebugJSON() {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// prepare a serializable structure
	snapshot := make(map[string][]map[string]string)

	for roomID, room := range h.Rooms {
		room.mu.RLock()
		sockets := []map[string]string{}
		for _, s := range room.Sockets {
			sockets = append(sockets, map[string]string{
				"id":     s.ID,
				"name":   s.Name,
				"roomId": s.RoomID,
			})
		}
		room.mu.RUnlock()
		snapshot[roomID] = sockets
	}

	data, _ := json.MarshalIndent(snapshot, "", "  ")
	fmt.Println("===== HUB JSON STATE =====")
	fmt.Println(string(data))
	fmt.Println("==========================")
}
