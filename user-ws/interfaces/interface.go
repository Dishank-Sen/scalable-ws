package interfaces

import (
	"net/http"

	"github.com/Dishank-Sen/scalable-ws/internal/websocket/hub"
	"github.com/gorilla/websocket"
)

type WsServer interface{
	UpgradeConnection(w http.ResponseWriter, r *http.Request, h http.Header) (*websocket.Conn, error)
	AddUser(roomId string, name string, conn *websocket.Conn) (*hub.Socket)
	RemoveUser(socket *hub.Socket)
	BroadcastChat(socket *hub.Socket, message []byte)
	BroadcastToRelayer(socket *hub.Socket, msgType string,message []byte)
	BroadcastChatFromRelayer(socket *hub.Socket)
	PreviewHub()
}