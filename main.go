package main

import (
	"log"
	"today-events/cmd/api"
)

func main() {
	server := api.NewAPIServer(":8000")
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
