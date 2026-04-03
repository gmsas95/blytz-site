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

	processed, err := app.Provisioning.ProcessPendingJobs(context.Background(), app.CloudflareExecutor)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("smoke deploy processed %d provisioning jobs", len(processed))
	for _, job := range processed {
		log.Printf("job=%s site=%s status=%s", job.ID, job.SiteID, job.Status)
	}
}
