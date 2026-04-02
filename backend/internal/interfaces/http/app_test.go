package http

import (
	"context"
	"errors"
	"testing"

	"github.com/blytz-site/control-plane/internal/config"
)

func TestNewAppRequiresDatabaseOutsideDevAndTest(t *testing.T) {
	_, err := NewApp(context.Background(), config.Config{AppEnv: "production", HTTPAddr: ":0", BaseDomain: "blytz.site"})
	if !errors.Is(err, ErrDatabaseRequired) {
		t.Fatalf("expected ErrDatabaseRequired, got %v", err)
	}
}
