package main

import (
	"log"

	"todo-api/cmd/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
