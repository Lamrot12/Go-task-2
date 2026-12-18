package main

import (
	"log"
	"net/http"

	"user-api/initiator"
)

func main() {
	app, err := initiator.NewApplication()
	if err != nil {
		log.Fatalf("starting application: %v", err)
	}
	defer app.Close()

	server := &http.Server{
		Addr:    ":8080",
		Handler: app.Router,
	}

	app.Platform.Logger.Info("HTTP server starting", "address", server.Addr)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP server failed: %v", err)
	}
}
