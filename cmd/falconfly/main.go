package main

import (
	"log"

	"app/internal/server"
)

func main() {
	app := server.NewServer()
	if err := app.Listen(":3000"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
