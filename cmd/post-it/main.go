package main

import (
	"log"
	"net/http"
	"time"

	"post-it/internal/adapter/rest"
)

func main() {
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           httpapi.NewRouter(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Post-it listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
