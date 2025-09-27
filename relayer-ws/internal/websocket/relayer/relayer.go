package relayer

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/Dishank-Sen/scalable-ws/types"
	"github.com/gorilla/websocket"
)

type Server struct {
	ID      string
	Conn *websocket.Conn
}

type Relayer struct {
	Servers map[string]*Server
	RoomMap map[string][]*Server
	mu    sync.RWMutex
}

func NewRelayer() *Relayer {
	return &Relayer{
		Servers: make(map[string]*Server),
		RoomMap: make(map[string][]*Server),
	}
}

func (r *Relayer) AddServer(serverID string, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()

	server := &Server{
		ID:   serverID,
		Conn: conn,
	}
	r.Servers[serverID] = server
	fmt.Println("server added")
}

func (r *Relayer) RemoveServer(serverID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// remove from Servers
	delete(r.Servers, serverID)
	fmt.Println("server removed")

	// also clean up from all rooms
	for roomID, servers := range r.RoomMap {
		newList := make([]*Server, 0, len(servers))
		for _, s := range servers {
			if s.ID != serverID {
				newList = append(newList, s)
			}
		}
		r.RoomMap[roomID] = newList
	}
}

func (r *Relayer) ensureRoom(roomID string) {
	if r.RoomMap == nil {
		r.RoomMap = make(map[string][]*Server)
	}
	if _, ok := r.RoomMap[roomID]; !ok {
		r.RoomMap[roomID] = []*Server{}
	}
}


func (r *Relayer) JoinRoom(roomID, serverID string) {
	fmt.Println("joining room...")
	r.mu.Lock()
	defer r.mu.Unlock()

	r.ensureRoom(roomID)
	server, ok := r.Servers[serverID]
	if !ok {
		log.Printf("server %s not found, cannot join room %s", serverID, roomID)
		return
	}

	servers, exists := r.RoomMap[roomID]
	if !exists {
		r.RoomMap[roomID] = []*Server{server}
		return
	}

	// prevent duplicates
	for _, s := range servers {
		if s.ID == serverID {
			return
		}
	}
	r.RoomMap[roomID] = append(servers, server)
	fmt.Println("room joined")
}

func (r *Relayer) LeaveRoom(roomID, serverID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	servers, ok := r.RoomMap[roomID]
	if !ok {
		return // room not found
	}

	// filter out the server
	newList := make([]*Server, 0, len(servers))
	for _, s := range servers {
		if s.ID != serverID {
			newList = append(newList, s)
		}
	}

	if len(newList) == 0 {
		// no servers left, cleanup room
		delete(r.RoomMap, roomID)
		fmt.Println("room cleanup")
	} else {
		r.RoomMap[roomID] = newList
	}
}


func (r *Relayer) Broadcast(roomID, senderID string, msg []byte) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	servers, ok := r.RoomMap[roomID]
	if !ok {
		fmt.Println("no server in the room")
		return
	}

	// Parse the incoming JSON
	var chatMsg types.ChatMessage
	if err := json.Unmarshal(msg, &chatMsg); err != nil {
		log.Println("failed to parse message:", err)
		return
	}

	// Extract only the message field
	messageToSend := []byte(chatMsg.Message)

	for _, server := range servers {
		err := server.Conn.WriteMessage(websocket.TextMessage, messageToSend)
		if err != nil {
			log.Printf("failed to send to server %s: %v", server.ID, err)
			server.Conn.Close()
			go r.RemoveServer(server.ID)
		} else {
			fmt.Println("message broadcast:", string(messageToSend))
		}
	}
}


func (r *Relayer) DebugServers() {
    r.mu.RLock()
    defer r.mu.RUnlock()

    snapshot := make(map[string]interface{})

    // Add all servers
    serversList := []map[string]string{}
    for id := range r.Servers {
        serversList = append(serversList, map[string]string{
            "id": id,
        })
    }
    snapshot["servers"] = serversList

    // Add room mappings
    roomMap := make(map[string][]string)
    for roomID, servers := range r.RoomMap {
        ids := []string{}
        for _, s := range servers {
            ids = append(ids, s.ID)
        }
        roomMap[roomID] = ids
    }
    snapshot["rooms"] = roomMap

    data, err := json.MarshalIndent(snapshot, "", "  ")
    if err != nil {
        log.Println("failed to marshal servers debug info:", err)
        return
    }

    log.Println("===== RELAYER STATE =====")
    log.Println(string(data))
    log.Println("=========================")
}
