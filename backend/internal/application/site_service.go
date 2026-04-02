package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/blytz-site/control-plane/internal/domain"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

var (
	ErrInvalidSiteName       = errors.New("invalid site name")
	ErrInvalidSiteSlug       = errors.New("invalid site slug")
	ErrInvalidTemplate       = errors.New("invalid template")
	ErrTemplateNotFound      = errors.New("template not found")
	ErrInvalidPlan           = errors.New("invalid plan code")
	ErrMissingSubscription   = errors.New("missing subscription id")
	ErrSubscriptionNotFound  = errors.New("subscription not found")
	ErrSubscriptionNotActive = errors.New("subscription is not active")
	ErrPlanMismatch          = errors.New("subscription plan does not match requested plan")
)

type SiteService struct {
	sites         SiteRepository
	templates     TemplateRepository
	subscriptions SubscriptionRepository
	jobs          ProvisionJobRepository
	audit         AuditEventRepository
	baseDomain    string
}

type CreateSiteResult struct {
	Site         domain.Site         `json:"site"`
	ProvisionJob domain.ProvisionJob `json:"provision_job"`
}

func NewSiteService(sites SiteRepository, templates TemplateRepository, subscriptions SubscriptionRepository, jobs ProvisionJobRepository, audit AuditEventRepository, baseDomain string) SiteService {
	return SiteService{sites: sites, templates: templates, subscriptions: subscriptions, jobs: jobs, audit: audit, baseDomain: strings.TrimSpace(baseDomain)}
}

func (s SiteService) CreateSite(ctx context.Context, input domain.CreateSiteInput) (CreateSiteResult, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return CreateSiteResult{}, ErrInvalidSiteName
	}

	slug := strings.TrimSpace(strings.ToLower(input.Slug))
	if !slugPattern.MatchString(slug) {
		return CreateSiteResult{}, ErrInvalidSiteSlug
	}

	plan := strings.TrimSpace(strings.ToLower(input.PlanCode))
	if plan != "creator" && plan != "pro" {
		return CreateSiteResult{}, ErrInvalidPlan
	}

	subscriptionID := strings.TrimSpace(input.SubscriptionID)
	if subscriptionID == "" {
		return CreateSiteResult{}, ErrMissingSubscription
	}

	subscription, found, err := s.subscriptions.GetSubscriptionByID(ctx, subscriptionID)
	if err != nil {
		return CreateSiteResult{}, err
	}
	if !found {
		return CreateSiteResult{}, ErrSubscriptionNotFound
	}
	if !subscription.IsActiveForProvisioning() {
		return CreateSiteResult{}, ErrSubscriptionNotActive
	}
	if subscription.PlanCode != plan {
		return CreateSiteResult{}, ErrPlanMismatch
	}

	templateCode := strings.TrimSpace(input.Template)
	if templateCode == "" {
		return CreateSiteResult{}, ErrInvalidTemplate
	}

	template, found, err := s.templates.GetByCode(ctx, templateCode)
	if err != nil {
		return CreateSiteResult{}, err
	}
	if !found {
		return CreateSiteResult{}, ErrTemplateNotFound
	}

	site := domain.Site{
		ID:              generateID(),
		SubscriptionID:  subscription.ID,
		UserID:          subscription.UserID,
		Name:            name,
		Slug:            slug,
		TemplateCode:    template.Code,
		TemplateVersion: template.TemplateVersion,
		EmDashVersion:   template.EmDashVersion,
		Status:          domain.SiteStatusRequested,
	}

	if s.baseDomain != "" {
		site.SiteURL = fmt.Sprintf("https://%s.%s", slug, s.baseDomain)
	}

	persistedSite, err := s.sites.CreateSite(ctx, site)
	if err != nil {
		return CreateSiteResult{}, err
	}

	payloadJSON, err := json.Marshal(map[string]string{
		"site_id":       persistedSite.ID,
		"template_code": persistedSite.TemplateCode,
		"site_url":      persistedSite.SiteURL,
	})
	if err != nil {
		return CreateSiteResult{}, err
	}

	job := domain.ProvisionJob{
		ID:             generateID(),
		SiteID:         persistedSite.ID,
		JobType:        domain.ProvisionJobTypeInitialProvision,
		Status:         domain.ProvisionJobStatusPending,
		AttemptCount:   0,
		MaxAttempts:    3,
		IdempotencyKey: persistedSite.ID + ":initial_provision",
		PayloadJSON:    string(payloadJSON),
	}

	persistedJob, err := s.jobs.CreateProvisionJob(ctx, job)
	if err != nil {
		return CreateSiteResult{}, err
	}

	auditMetadata, err := json.Marshal(map[string]string{
		"site_id":          persistedSite.ID,
		"provision_job_id": persistedJob.ID,
		"template_code":    persistedSite.TemplateCode,
	})
	if err != nil {
		return CreateSiteResult{}, err
	}

	_, err = s.audit.CreateAuditEvent(ctx, domain.AuditEvent{
		ID:           generateID(),
		ActorType:    domain.AuditActorTypeSystem,
		EntityType:   domain.AuditEntityTypeSite,
		EntityID:     persistedSite.ID,
		Action:       domain.AuditActionCreateSite,
		Outcome:      domain.AuditOutcomeSuccess,
		Summary:      "site created and queued for provisioning",
		MetadataJSON: string(auditMetadata),
	})
	if err != nil {
		return CreateSiteResult{}, err
	}

	return CreateSiteResult{Site: persistedSite, ProvisionJob: persistedJob}, nil
}

func generateID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf)
}
