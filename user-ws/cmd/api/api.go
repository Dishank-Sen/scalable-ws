package api

import (
	"log"
	"net"
	"net/http"
	"time"

	"github.com/Dishank-Sen/scalable-ws/internal/websocket/hub"
	"github.com/Dishank-Sen/scalable-ws/internal/websocket/server"
	"github.com/Dishank-Sen/scalable-ws/services/routes"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type APIServer struct{
	addr string
	ID string
	Hub *hub.Hub
	Running bool
}

func NewAPIServer(addr string, serverID string) *APIServer{
	hub := hub.NewHub()
	return &APIServer{
		addr: addr,
		ID: serverID,
		Hub: hub,
		Running: false,
	}
}

func (s *APIServer) Run(){
	router := mux.NewRouter()
	subRouter := router.PathPrefix("/api/v1").Subrouter()

	wsServer := server.NewWSServer(s.Hub)
	handler := routes.NewHandler(wsServer)
	handler.RegisterRoutes(subRouter)

	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatal("failed to listen:", err)
	}

	s.Running = true
	log.Println("server running on", s.addr)

	// This blocks but the server is ready now
	if err := http.Serve(ln, router); err != nil {
		log.Fatal("server error:", err)
	}
}


func (s *APIServer) ConnectToRelayer(){
	for {
		if !s.Running {
			time.Sleep(100 * time.Millisecond) // wait a bit if server not ready
			continue
		}

		relayerURL := "ws://localhost:8080/api/v1/relay?serverID=" + s.ID
		conn, _, err := websocket.DefaultDialer.Dial(relayerURL, nil)
		if err != nil {
			log.Println("failed to connect to relayer, retrying in 500ms:", err)
			time.Sleep(500 * time.Millisecond)
			continue // retry
		}

		log.Println("connected to relayer")
		s.Hub.Conn = conn
		break // success, exit loop
	}
}
