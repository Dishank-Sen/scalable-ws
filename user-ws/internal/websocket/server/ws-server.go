package server

import (
	"fmt"
	"net/http"

	"github.com/Dishank-Sen/scalable-ws/internal/websocket/hub"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize: 1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WsServer struct{
	upgrader websocket.Upgrader
	hub *hub.Hub
}

func NewWSServer(hub *hub.Hub) *WsServer{
	return &WsServer{
		upgrader: upgrader,
		hub: hub,
	}
}


func (ws *WsServer) UpgradeConnection(w http.ResponseWriter, r *http.Request, h http.Header) (*websocket.Conn, error){
	return ws.upgrader.Upgrade(w, r, h)
}

func (ws *WsServer) AddUser(roomId string, name string, conn *websocket.Conn) (*hub.Socket){
	room := ws.hub.GetRoom(roomId)
	socket := room.AddSocket(name, conn)
	ws.BroadcastToRelayer(socket, "join-room", nil)
	return socket
}

func (ws *WsServer) RemoveUser(socket *hub.Socket){
	room := ws.hub.GetRoom(socket.RoomID)
	room.RemoveSocket(socket)
	ws.BroadcastToRelayer(socket, "exit-room", nil)
}

func (ws *WsServer) BroadcastChat(socket *hub.Socket, message []byte){
	room := ws.hub.GetRoom(socket.RoomID)
	room.Broadcast(socket.ID, message)
}

func (ws *WsServer) BroadcastChatFromRelayer(socket *hub.Socket){
	_, msg, err := ws.hub.Conn.ReadMessage()
	fmt.Println("received message from relayer: ", string(msg))
	if err != nil{
		fmt.Println("error in reading msg from relayer: ",err)
	}
	ws.BroadcastChat(socket, msg)
}

func (ws *WsServer) BroadcastToRelayer(socket *hub.Socket, msgType string, message []byte){
	msg := hub.ChatMessage{
		Type: msgType,
		RoomID: socket.RoomID,
		Sender: socket.Name,
		Message: string(message),
	}
	ws.hub.BroadcastToRelayer(msg)
}

func (ws *WsServer) PreviewHub(){
	ws.hub.DebugJSON()
}