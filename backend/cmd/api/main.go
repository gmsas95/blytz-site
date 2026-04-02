package main

import (
	"log"

	"github.com/blytz-site/control-plane/internal/config"
	transport "github.com/blytz-site/control-plane/internal/interfaces/http"
)

func main() {
	cfg := config.Load()
	server := transport.NewServer(cfg)

	log.Printf("api listening on %s", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
