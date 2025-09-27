package routes

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Dishank-Sen/scalable-ws/interfaces"
	"github.com/Dishank-Sen/scalable-ws/internal/websocket/server"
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
	router.HandleFunc("/joinRoom", h.wsHandler)
    router.HandleFunc("/test", h.test)
}

func (h *Handler) test(w http.ResponseWriter, r *http.Request){
    fmt.Println("test triggered")
}

func (h *Handler) wsHandler(w http.ResponseWriter, r *http.Request) {
    roomID := r.URL.Query().Get("roomId")
    name := r.URL.Query().Get("name")

    if roomID == "" {
        utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("no room id provided"))
        return
    }

    if name == "" {
        utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("no name provided"))
        return
    }

    log.Println("User is joining room:", roomID)

    // Upgrade HTTP -> WebSocket
    conn, err := h.wsServer.UpgradeConnection(w, r, nil)
    if err != nil {
        log.Println("upgrade:", err)
        return // no WriteJSON here
    }

    socket := h.wsServer.AddUser(roomID, name, conn)

    // print the hub object
    h.wsServer.PreviewHub()

    // Now handle the WebSocket connection
    go func() {
        defer func() {
            conn.Close()
            h.wsServer.RemoveUser(socket)
        }()

        for {
            // Read a message from the client
            _, msg, err := conn.ReadMessage()
            if err != nil {
                log.Println("ReadMessage error:", err)
                h.wsServer.RemoveUser(socket)
                break
            }
            log.Printf("Received from: %s, roomId: %s, ID: %s, msg: %s\n", socket.Name, socket.RoomID, socket.ID, string(msg))

            // broadcast to all relayer
            h.wsServer.BroadcastToRelayer(socket, "chat",msg)

            // receive message from relayer and broadcast to client
            h.wsServer.BroadcastChatFromRelayer(socket)
        }
    }()
}
