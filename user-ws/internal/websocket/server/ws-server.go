package server

import (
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
	return room.AddSocket(name, conn)
}

func (ws *WsServer) RemoveUser(socket *hub.Socket){
	room := ws.hub.GetRoom(socket.RoomID)
	room.RemoveSocket(socket)
}

func (ws *WsServer) BroadcastChat(socket *hub.Socket, message []byte){
	room := ws.hub.GetRoom(socket.RoomID)
	room.Broadcast(socket.ID, message)
}