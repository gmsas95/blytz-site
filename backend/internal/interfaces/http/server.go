package http

import (
	"context"
	stdhttp "net/http"
	"time"

	"github.com/blytz-site/control-plane/internal/config"
)

func NewServer(cfg config.Config) *stdhttp.Server {
	app, err := NewApp(context.Background(), cfg)
	if err != nil {
		panic(err)
	}

	return &stdhttp.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           routes(cfg, app),
		ReadHeaderTimeout: 5 * time.Second,
	}
}
