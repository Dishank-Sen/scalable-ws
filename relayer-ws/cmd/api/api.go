package api

import (
	"log"
	"net/http"

	"github.com/Dishank-Sen/scalable-ws/internal/websocket/relayer"
	"github.com/Dishank-Sen/scalable-ws/internal/websocket/server"
	"github.com/Dishank-Sen/scalable-ws/services/routes"
	"github.com/gorilla/mux"
)

type APIServer struct{
	addr string
}

func NewAPIServer(addr string) *APIServer{
	return &APIServer{
		addr: addr,
	}
}

func (s *APIServer) Run() error{
	router := mux.NewRouter()
	subRouter := router.PathPrefix("/api/v1").Subrouter()
	relayer := relayer.NewRelayer()

	wsServer := server.NewWSServer(relayer)

	handler := routes.NewHandler(wsServer)
	handler.RegisterRoutes(subRouter)

	log.Println("relayer server running on port ",s.addr)
	return http.ListenAndServe(s.addr, router)
}
