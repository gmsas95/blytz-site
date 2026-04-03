package memory

import (
	"context"
	"errors"
	"sync"

	"github.com/blytz-site/control-plane/internal/domain"
)

var errSiteSlugExists = errors.New("site slug already exists")

type Store struct {
	mu            sync.RWMutex
	templates     []domain.SiteTemplate
	sites         []domain.Site
	subscriptions []domain.Subscription
	jobs          []domain.ProvisionJob
	jobSteps      []domain.ProvisionJobStep
	auditEvents   []domain.AuditEvent
}

func NewStore() *Store {
	return &Store{
		templates:     domain.ApprovedSiteTemplates(),
		sites:         []domain.Site{},
		subscriptions: []domain.Subscription{},
		jobs:          []domain.ProvisionJob{},
		jobSteps:      []domain.ProvisionJobStep{},
		auditEvents:   []domain.AuditEvent{},
	}
}

func (s *Store) ListActive(_ context.Context) ([]domain.SiteTemplate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.SiteTemplate, len(s.templates))
	copy(items, s.templates)
	return items, nil
}

func (s *Store) GetByCode(_ context.Context, code string) (domain.SiteTemplate, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, item := range s.templates {
		if item.Code == code {
			return item, true, nil
		}
	}

	return domain.SiteTemplate{}, false, nil
}

func (s *Store) CreateSite(_ context.Context, site domain.Site) (domain.Site, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.sites {
		if existing.Slug == site.Slug {
			return domain.Site{}, errSiteSlugExists
		}
	}

	s.sites = append(s.sites, site)
	return site, nil
}

func (s *Store) ListSites(_ context.Context) ([]domain.Site, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.Site, len(s.sites))
	copy(items, s.sites)
	return items, nil
}

func (s *Store) UpdateSiteProvisioningResources(_ context.Context, update domain.SiteProvisionUpdate) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index, item := range s.sites {
		if item.ID == update.SiteID {
			item.WorkerName = update.WorkerName
			item.D1DatabaseID = update.D1DatabaseID
			item.R2BucketName = update.R2BucketName
			s.sites[index] = item
			return nil
		}
	}

	return nil
}

func (s *Store) GetSubscriptionByID(_ context.Context, id string) (domain.Subscription, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, item := range s.subscriptions {
		if item.ID == id {
			return item, true, nil
		}
	}

	return domain.Subscription{}, false, nil
}

func (s *Store) UpsertSubscription(_ context.Context, subscription domain.Subscription) (domain.Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index, item := range s.subscriptions {
		if item.ID == subscription.ID {
			s.subscriptions[index] = subscription
			return subscription, nil
		}
	}

	s.subscriptions = append(s.subscriptions, subscription)
	return subscription, nil
}

func (s *Store) CreateProvisionJob(_ context.Context, job domain.ProvisionJob) (domain.ProvisionJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.jobs = append(s.jobs, job)
	return job, nil
}

func (s *Store) ListProvisionJobs(_ context.Context) ([]domain.ProvisionJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.ProvisionJob, len(s.jobs))
	copy(items, s.jobs)
	return items, nil
}

func (s *Store) UpdateProvisionJobStatus(_ context.Context, id string, status string, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for index, item := range s.jobs {
		if item.ID == id {
			item.Status = status
			s.jobs[index] = item
			return nil
		}
	}

	return nil
}

func (s *Store) CreateProvisionJobStep(_ context.Context, step domain.ProvisionJobStep) (domain.ProvisionJobStep, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.jobSteps = append(s.jobSteps, step)
	return step, nil
}

func (s *Store) ListProvisionJobSteps(_ context.Context, jobID string) ([]domain.ProvisionJobStep, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.ProvisionJobStep, 0)
	for _, item := range s.jobSteps {
		if item.JobID == jobID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *Store) CreateAuditEvent(_ context.Context, event domain.AuditEvent) (domain.AuditEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.auditEvents = append(s.auditEvents, event)
	return event, nil
}

func (s *Store) ListAuditEvents(_ context.Context) ([]domain.AuditEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.AuditEvent, len(s.auditEvents))
	copy(items, s.auditEvents)
	return items, nil
}
