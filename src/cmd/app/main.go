package main

import (
	"log"

	"bckndlab2/src/internal/router"
	"bckndlab2/src/internal/storage"
)

func main() {
	store := storage.NewStore()
	r := router.SetupRouter(store)
	if err := r.Run(); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
