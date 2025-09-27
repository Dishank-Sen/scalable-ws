package main

import (
	"log"
	"os"
	"sync"

	"github.com/Dishank-Sen/scalable-ws/cmd/api"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

var m sync.Mutex

func main(){
	if err := godotenv.Load(); err != nil{
		log.Fatal(err)
	}

	serverID := uuid.New().String()
	port := os.Getenv("PORT")
	server := api.NewAPIServer(port, serverID)
	
	go server.Run()
	go server.ConnectToRelayer()

	select{}
}