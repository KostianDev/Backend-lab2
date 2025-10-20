package main

import (
	"log"

	"bckndlab2/router"
)

func main() {
	r := router.SetupRouter()
	if err := r.Run(); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
