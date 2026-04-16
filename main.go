package main

import (
	"ascii-art-web-stylize/internal/server"
	"log"
	"net/http"
)

const addr = ":9090"

func main() {
	app, err := server.NewApp()
	if err != nil {
		log.Fatalf("startup error: %v", err)
	}

	log.Printf("ASCII-ART-WEB running on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, app.Routes()); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
