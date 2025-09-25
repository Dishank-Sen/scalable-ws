package main

import (
	"log"
	"os"
	"github.com/Dishank-Sen/scalable-ws/cmd/api"
	"github.com/joho/godotenv"
)




func main(){
	if err := godotenv.Load(); err != nil{
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	server := api.NewAPIServer(port)
	
	if err := server.Run(); err != nil{
		log.Fatal(err)
	}
}