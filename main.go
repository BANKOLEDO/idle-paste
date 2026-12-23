package main

import (
	"embed"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
)

//go:embed web/*
var site embed.FS

func main() {
	dbPath := os.Getenv("IDLE_PASTE_DB")
	if dbPath == "" {
		dbPath = "idle-paste.db"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		log.Fatalf("invalid PORT %q: must be a number from 1 to 65535", port)
	}

	store, err := openStore(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer store.close()
	if err := store.expire(); err != nil {
		log.Fatal(err)
	}
	go store.sweep()

	handler, err := newHandler(store, site)
	if err != nil {
		log.Fatal(err)
	}
	address := ":" + port
	log.Printf("Idle Paste listening on http://localhost:%s", port)
	if err := http.ListenAndServe(address, handler); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
