package main

import (
	"log"
	"net/http"
	"time"

	"github.com/bcampagnoli/go-crud/internal/store"
)

const addr = "localhost:3000"

func main() {
	server := &http.Server{
		Addr:              addr,
		Handler:           newRouter(store.NewUserRepo()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}

	log.Printf("listening on http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
