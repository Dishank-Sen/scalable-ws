package interfaces

import (
	"net/http"
	"github.com/gorilla/websocket"
)

type WsServer interface{
	UpgradeConnection(w http.ResponseWriter, r *http.Request, h http.Header) (*websocket.Conn, error)
	AddServer(serverID string, conn *websocket.Conn)
	RemoveServer(serverID string)
	Broadcast(roomID string,serveID string, msg []byte)
	JoinRoom(roomID string, serverID string)
	LeaveRoom(roomID string, serverID string)
	Preview()
}