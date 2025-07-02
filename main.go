package main

import (
	"log"
	"net/http"
	"os"

	"triple-s/internal" // если `InitServer` внутри internal/server.go с package internal
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: triple-s <port> <data_dir>")
	}
	port := os.Args[1]
	dataDir := os.Args[2]

	err := os.MkdirAll(dataDir, 0755)
	if err != nil {
		log.Fatalf("Failed to create data dir: %v", err)
	}

	server := internal.InitServer(dataDir)

	log.Printf("Listening on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, server))
}
