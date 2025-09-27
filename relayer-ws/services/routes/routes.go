package routes

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/Dishank-Sen/scalable-ws/interfaces"
	"github.com/Dishank-Sen/scalable-ws/internal/websocket/server"
	"github.com/Dishank-Sen/scalable-ws/types"
	"github.com/Dishank-Sen/scalable-ws/utils"
	"github.com/gorilla/mux"
)

type Handler struct{
	wsServer interfaces.WsServer
}

func NewHandler(wsServer *server.WsServer) *Handler{
	return &Handler{
		wsServer: wsServer,
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router){
    router.HandleFunc("/relay", h.relayerHandler)
    router.HandleFunc("/test", h.test)
}

func (h *Handler) test(w http.ResponseWriter, r *http.Request){
    fmt.Println("test triggered")
}

func (h *Handler) relayerHandler(w http.ResponseWriter, r *http.Request) {
    serverID := r.URL.Query().Get("serverID")

    if serverID == "" {
        utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("no server id provided"))
        return
    }

    log.Println("server is connecting:", serverID)

    // Upgrade HTTP -> WebSocket
    conn, err := h.wsServer.UpgradeConnection(w, r, nil)
    if err != nil {
        log.Println("upgrade:", err)
        return // no WriteJSON here
    }

    // add server entry in relayer server
    h.wsServer.AddServer(serverID, conn)

    h.wsServer.Preview()

    // Now handle the WebSocket connection
    go func() {
        defer func() {
            conn.Close()
            h.wsServer.RemoveServer(serverID)
        }()

        for {
            // Read a message from the server
            _, msg, err := conn.ReadMessage()
            if err != nil {
                log.Println("ReadMessage error:", err)
                h.wsServer.RemoveServer(serverID)
                break
            }

            var chatMsg types.ChatMessage
            if err := json.Unmarshal(msg, &chatMsg); err != nil {
                log.Println("invalid message format:", err)
                continue
            }

            switch chatMsg.Type {
            case "chat":
                log.Printf("[CHAT] room=%s sender=%s msg=%s\n", chatMsg.RoomID, chatMsg.Sender, chatMsg.Message)
                // handle chat: broadcast to room
                payload, err := json.Marshal(chatMsg)
                if err != nil {
                    log.Println("failed to marshal chat message:", err)
                    return
                }
                h.wsServer.Broadcast(chatMsg.RoomID, serverID, payload)

            case "join-room":
                log.Printf("[JOIN] user=%s joined room=%s\n", chatMsg.Sender, chatMsg.RoomID)
                h.wsServer.JoinRoom(chatMsg.RoomID, serverID)
                h.wsServer.Preview()


            case "exit-room":
                log.Printf("[EXIT] user=%s left room=%s\n", chatMsg.Sender, chatMsg.RoomID)
                h.wsServer.LeaveRoom(chatMsg.RoomID, serverID)
                h.wsServer.Preview()

            default:
                log.Printf("[UNKNOWN] %s\n", msg)
            }
        }
    }()
}
