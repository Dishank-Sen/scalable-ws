package server

import (
	"fmt"
	"net/http"

	"github.com/Dishank-Sen/scalable-ws/internal/websocket/relayer"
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
	relayer *relayer.Relayer
}

func NewWSServer(relayer *relayer.Relayer) *WsServer{
	return &WsServer{
		upgrader: upgrader,
		relayer: relayer,
	}
}


func (ws *WsServer) UpgradeConnection(w http.ResponseWriter, r *http.Request, h http.Header) (*websocket.Conn, error){
	return ws.upgrader.Upgrade(w, r, h)
}

func (ws *WsServer) AddServer(serverID string, conn *websocket.Conn){
	ws.relayer.AddServer(serverID, conn)
}

func (ws *WsServer) RemoveServer(serverID string){
	ws.relayer.RemoveServer(serverID)
}

func (ws *WsServer) JoinRoom(roomID string, serverID string){
	ws.relayer.JoinRoom(roomID, serverID)
	fmt.Println("room joined - ws-server")
}

func (ws *WsServer) LeaveRoom(roomID string, serverID string){
	ws.relayer.LeaveRoom(roomID, serverID)
}

func (ws *WsServer) Broadcast(roomID string,serveID string, msg []byte){
	ws.relayer.Broadcast(roomID, serveID, msg)
}

func (ws *WsServer) Preview(){
	ws.relayer.DebugServers()
}