package main

import (
	"context"
	"log"

	"github.com/blytz-site/control-plane/internal/config"
	transport "github.com/blytz-site/control-plane/internal/interfaces/http"
)

func main() {
	cfg := config.Load()
	app, err := transport.NewApp(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = app.Close() }()

	pending, err := app.Provisioning.ListPendingJobs(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("worker discovered %d pending provisioning jobs; execution not implemented yet", len(pending))
}
