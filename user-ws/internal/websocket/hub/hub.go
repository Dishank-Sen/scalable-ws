package hub

import (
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

// Room holds all sockets in one room
type Room struct {
	ID      string
	Sockets map[string]*Socket // keyed by socket/ID
	mu      sync.RWMutex
}

// Hub manages all rooms
type Hub struct {
	Rooms map[string]*Room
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
