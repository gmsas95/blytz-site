package postgres

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/blytz-site/control-plane/internal/domain"
	"github.com/blytz-site/control-plane/migrations"
)

type Store struct {
	db *sql.DB
}

func NewStore(databaseURL string) (*Store, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) Setup(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			name TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		return err
	}

	for _, name := range migrations.Names() {
		applied, err := s.migrationApplied(ctx, name)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		if _, err := s.db.ExecContext(ctx, migrations.SQL(name)); err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, name); err != nil {
			return err
		}
	}

	return s.seedApprovedTemplates(ctx)
}

func (s *Store) migrationApplied(ctx context.Context, name string) (bool, error) {
	row := s.db.QueryRowContext(ctx, `SELECT 1 FROM schema_migrations WHERE name = $1`, name)
	var one int
	if err := row.Scan(&one); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *Store) seedApprovedTemplates(ctx context.Context) error {
	for _, spec := range domain.ApprovedTemplateSpecs() {
		featuresJSON, err := json.Marshal(spec.Features)
		if err != nil {
			return err
		}

		_, err = s.db.ExecContext(ctx, `
			INSERT INTO site_templates (code, name, description, source_type, artifact_ref, emdash_version, template_version, preview_image_url, features_json, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), $9::jsonb, true)
			ON CONFLICT (code) DO UPDATE SET
				name = EXCLUDED.name,
				description = EXCLUDED.description,
				source_type = EXCLUDED.source_type,
				artifact_ref = EXCLUDED.artifact_ref,
				emdash_version = EXCLUDED.emdash_version,
				template_version = EXCLUDED.template_version,
				preview_image_url = EXCLUDED.preview_image_url,
				features_json = EXCLUDED.features_json,
				is_active = EXCLUDED.is_active,
				updated_at = NOW()
		`, spec.Code, spec.Name, spec.Description, spec.SourceType, spec.ArtifactRef, spec.EmDashVersion, spec.TemplateVersion, spec.PreviewImageURL, string(featuresJSON))
		if err != nil {
			return err
		}
	}

	return nil
}

func MigrationText() string {
	return migrations.Initial()
}

func HasEmbeddedMigration() bool {
	for _, name := range migrations.Names() {
		if len(bytes.TrimSpace([]byte(migrations.SQL(name)))) == 0 {
			return false
		}
	}
	return true
}

func (s *Store) ListActive(ctx context.Context) ([]domain.SiteTemplate, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT code, name, description, emdash_version, template_version, COALESCE(preview_image_url, ''), COALESCE(features_json, '[]')
		FROM site_templates
		WHERE is_active = true
		ORDER BY code ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.SiteTemplate{}
	for rows.Next() {
		var item domain.SiteTemplate
		var featuresJSON string
		if err := rows.Scan(&item.Code, &item.Name, &item.Description, &item.EmDashVersion, &item.TemplateVersion, &item.PreviewImageURL, &featuresJSON); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(featuresJSON), &item.Features); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (s *Store) GetByCode(ctx context.Context, code string) (domain.SiteTemplate, bool, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT code, name, description, emdash_version, template_version, COALESCE(preview_image_url, ''), COALESCE(features_json, '[]')
		FROM site_templates
		WHERE code = $1 AND is_active = true
	`, code)

	var item domain.SiteTemplate
	var featuresJSON string
	if err := row.Scan(&item.Code, &item.Name, &item.Description, &item.EmDashVersion, &item.TemplateVersion, &item.PreviewImageURL, &featuresJSON); err != nil {
		if err == sql.ErrNoRows {
			return domain.SiteTemplate{}, false, nil
		}
		return domain.SiteTemplate{}, false, err
	}

	if err := json.Unmarshal([]byte(featuresJSON), &item.Features); err != nil {
		return domain.SiteTemplate{}, false, err
	}

	return item, true, nil
}

func (s *Store) CreateSite(ctx context.Context, site domain.Site) (domain.Site, error) {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO sites (id, user_id, subscription_id, name, slug, template_code, template_version, emdash_version, status, site_url)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), $4, $5, $6, $7, $8, $9, NULLIF($10, ''))
	`, site.ID, site.UserID, site.SubscriptionID, site.Name, site.Slug, site.TemplateCode, site.TemplateVersion, site.EmDashVersion, site.Status, site.SiteURL)
	if err != nil {
		return domain.Site{}, err
	}
	return site, nil
}

func (s *Store) ListSites(ctx context.Context) ([]domain.Site, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, COALESCE(user_id, ''), COALESCE(subscription_id, ''), name, slug, template_code, template_version, emdash_version, status, COALESCE(site_url, ''), COALESCE(worker_name, ''), COALESCE(d1_database_id, ''), COALESCE(r2_bucket_name, '')
		FROM sites
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.Site{}
	for rows.Next() {
		var item domain.Site
		if err := rows.Scan(&item.ID, &item.UserID, &item.SubscriptionID, &item.Name, &item.Slug, &item.TemplateCode, &item.TemplateVersion, &item.EmDashVersion, &item.Status, &item.SiteURL, &item.WorkerName, &item.D1DatabaseID, &item.R2BucketName); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (s *Store) UpdateSiteProvisioningResources(ctx context.Context, update domain.SiteProvisionUpdate) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE sites
		SET worker_name = NULLIF($2, ''),
			d1_database_id = NULLIF($3, ''),
			r2_bucket_name = NULLIF($4, ''),
			updated_at = NOW()
		WHERE id = $1
	`, update.SiteID, update.WorkerName, update.D1DatabaseID, update.R2BucketName)
	return err
}

func (s *Store) GetSubscriptionByID(ctx context.Context, id string) (domain.Subscription, bool, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, COALESCE(user_id, ''), plan_code, COALESCE(currency_code, ''), COALESCE(unit_price_minor, 0), COALESCE(stripe_customer_id, ''), COALESCE(stripe_subscription_id, ''), status, COALESCE(EXTRACT(EPOCH FROM current_period_start)::bigint, 0), COALESCE(EXTRACT(EPOCH FROM current_period_end)::bigint, 0), cancel_at_period_end
		FROM subscriptions
		WHERE id = $1
	`, id)

	var item domain.Subscription
	if err := row.Scan(&item.ID, &item.UserID, &item.PlanCode, &item.CurrencyCode, &item.UnitPriceMinor, &item.StripeCustomerID, &item.StripeSubscriptionID, &item.Status, &item.CurrentPeriodStart, &item.CurrentPeriodEnd, &item.CancelAtPeriodEnd); err != nil {
		if err == sql.ErrNoRows {
			return domain.Subscription{}, false, nil
		}
		return domain.Subscription{}, false, err
	}

	return item, true, nil
}

func (s *Store) UpsertSubscription(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error) {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO subscriptions (id, user_id, plan_code, currency_code, unit_price_minor, stripe_customer_id, stripe_subscription_id, status, current_period_start, current_period_end, cancel_at_period_end)
		VALUES ($1, NULLIF($2, ''), $3, NULLIF($4, ''), $5, NULLIF($6, ''), NULLIF($7, ''), $8, TO_TIMESTAMP(NULLIF($9, 0)), TO_TIMESTAMP(NULLIF($10, 0)), $11)
		ON CONFLICT (id) DO UPDATE SET
			user_id = EXCLUDED.user_id,
			plan_code = EXCLUDED.plan_code,
			currency_code = EXCLUDED.currency_code,
			unit_price_minor = EXCLUDED.unit_price_minor,
			stripe_customer_id = EXCLUDED.stripe_customer_id,
			stripe_subscription_id = EXCLUDED.stripe_subscription_id,
			status = EXCLUDED.status,
			current_period_start = EXCLUDED.current_period_start,
			current_period_end = EXCLUDED.current_period_end,
			cancel_at_period_end = EXCLUDED.cancel_at_period_end,
			updated_at = NOW()
	`, subscription.ID, subscription.UserID, subscription.PlanCode, subscription.CurrencyCode, subscription.UnitPriceMinor, subscription.StripeCustomerID, subscription.StripeSubscriptionID, subscription.Status, subscription.CurrentPeriodStart, subscription.CurrentPeriodEnd, subscription.CancelAtPeriodEnd)
	if err != nil {
		return domain.Subscription{}, err
	}
	return subscription, nil
}

func (s *Store) CreateProvisionJob(ctx context.Context, job domain.ProvisionJob) (domain.ProvisionJob, error) {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO provision_jobs (id, site_id, job_type, status, attempt_count, max_attempts, idempotency_key, payload_json)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb)
	`, job.ID, job.SiteID, job.JobType, job.Status, job.AttemptCount, job.MaxAttempts, job.IdempotencyKey, job.PayloadJSON)
	if err != nil {
		return domain.ProvisionJob{}, err
	}
	return job, nil
}

func (s *Store) ListProvisionJobs(ctx context.Context) ([]domain.ProvisionJob, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, site_id, job_type, status, attempt_count, max_attempts, idempotency_key, COALESCE(payload_json::text, '{}')
		FROM provision_jobs
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.ProvisionJob{}
	for rows.Next() {
		var item domain.ProvisionJob
		if err := rows.Scan(&item.ID, &item.SiteID, &item.JobType, &item.Status, &item.AttemptCount, &item.MaxAttempts, &item.IdempotencyKey, &item.PayloadJSON); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (s *Store) UpdateProvisionJobStatus(ctx context.Context, id string, status string, lastError string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE provision_jobs
		SET status = $2,
			last_error = NULLIF($3, ''),
			updated_at = NOW(),
			started_at = CASE WHEN $2 = 'running' AND started_at IS NULL THEN NOW() ELSE started_at END,
			finished_at = CASE WHEN $2 IN ('failed', 'succeeded') THEN NOW() ELSE finished_at END
		WHERE id = $1
	`, id, status, lastError)
	return err
}

func (s *Store) CreateProvisionJobStep(ctx context.Context, step domain.ProvisionJobStep) (domain.ProvisionJobStep, error) {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO provision_job_steps (id, job_id, step_name, status, metadata_json, error_message)
		VALUES ($1, $2, $3, $4, $5::jsonb, NULLIF($6, ''))
	`, step.ID, step.JobID, step.StepName, step.Status, step.MetadataJSON, step.ErrorMessage)
	if err != nil {
		return domain.ProvisionJobStep{}, err
	}
	return step, nil
}

func (s *Store) ListProvisionJobSteps(ctx context.Context, jobID string) ([]domain.ProvisionJobStep, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, job_id, step_name, status, COALESCE(metadata_json::text, '{}'), COALESCE(error_message, '')
		FROM provision_job_steps
		WHERE job_id = $1
		ORDER BY created_at ASC
	`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.ProvisionJobStep{}
	for rows.Next() {
		var item domain.ProvisionJobStep
		if err := rows.Scan(&item.ID, &item.JobID, &item.StepName, &item.Status, &item.MetadataJSON, &item.ErrorMessage); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) CreateAuditEvent(ctx context.Context, event domain.AuditEvent) (domain.AuditEvent, error) {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO audit_events (id, actor_type, actor_id, entity_type, entity_id, action, outcome, summary, metadata_json)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5, $6, $7, $8, $9::jsonb)
	`, event.ID, event.ActorType, event.ActorID, event.EntityType, event.EntityID, event.Action, event.Outcome, event.Summary, event.MetadataJSON)
	if err != nil {
		return domain.AuditEvent{}, err
	}
	return event, nil
}

func (s *Store) ListAuditEvents(ctx context.Context) ([]domain.AuditEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, actor_type, COALESCE(actor_id, ''), entity_type, entity_id, action, outcome, summary, COALESCE(metadata_json::text, '{}')
		FROM audit_events
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.AuditEvent{}
	for rows.Next() {
		var item domain.AuditEvent
		if err := rows.Scan(&item.ID, &item.ActorType, &item.ActorID, &item.EntityType, &item.EntityID, &item.Action, &item.Outcome, &item.Summary, &item.MetadataJSON); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
