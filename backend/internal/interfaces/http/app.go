package http

import (
	"context"
	"errors"

	"github.com/blytz-site/control-plane/internal/application"
	"github.com/blytz-site/control-plane/internal/config"
	"github.com/blytz-site/control-plane/internal/domain"
	"github.com/blytz-site/control-plane/internal/infrastructure/persistence/memory"
	postgresstore "github.com/blytz-site/control-plane/internal/infrastructure/persistence/postgres"
)

var ErrDatabaseRequired = errors.New("database_url is required outside development and test environments")

type siteRepository interface {
	CreateSite(ctx context.Context, site domain.Site) (domain.Site, error)
	ListSites(ctx context.Context) ([]domain.Site, error)
}

type App struct {
	Templates    application.TemplateService
	Sites        application.SiteService
	Billing      application.BillingService
	Provisioning application.ProvisioningService
	sitesRepo    siteRepository
	closer       func() error
}

func NewApp(ctx context.Context, cfg config.Config) (*App, error) {
	if cfg.DatabaseURL != "" {
		store, err := postgresstore.NewStore(cfg.DatabaseURL)
		if err != nil {
			return nil, err
		}
		if err := store.Ping(ctx); err != nil {
			_ = store.Close()
			return nil, err
		}
		if err := store.Setup(ctx); err != nil {
			_ = store.Close()
			return nil, err
		}

		return &App{
			Templates:    application.NewTemplateService(store),
			Sites:        application.NewSiteService(store, store, store, store, store, cfg.BaseDomain),
			Billing:      application.NewBillingService(store, store),
			Provisioning: application.NewProvisioningService(store),
			sitesRepo:    store,
			closer:       store.Close,
		}, nil
	}

	if cfg.AppEnv != "development" && cfg.AppEnv != "test" {
		return nil, ErrDatabaseRequired
	}

	store := memory.NewStore()
	return &App{
		Templates:    application.NewTemplateService(store),
		Sites:        application.NewSiteService(store, store, store, store, store, cfg.BaseDomain),
		Billing:      application.NewBillingService(store, store),
		Provisioning: application.NewProvisioningService(store),
		sitesRepo:    store,
	}, nil
}

func (a *App) Close() error {
	if a == nil || a.closer == nil {
		return nil
	}
	return a.closer()
}

func (a *App) ListSites(ctx context.Context) ([]domain.Site, error) {
	return a.sitesRepo.ListSites(ctx)
}
