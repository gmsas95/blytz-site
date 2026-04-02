# Feature Checklist

This document tracks feature completion state.

## Completion Standard

Mark a feature `done` only when:

- code is implemented end-to-end
- tests required for that feature exist and pass
- required manual verification is complete
- no critical path is still a stub/mock/placeholder

Otherwise use `partially_done`.

## Foundation

| Feature | Status | Notes |
| --- | --- | --- |
| Repo scaffold | partially_done | Root, frontend, backend, and docs structure created |
| Progress tracking system | done | Canonical implementation roadmap and feature checklist added |
| Backend runnable baseline | partially_done | API entrypoint, config, health route, migration/embed setup path, and `go test ./...` passing |
| Frontend baseline | partially_done | Minimal Next app structure added; full app config/test setup still pending |

## Platform Core

| Feature | Status | Notes |
| --- | --- | --- |
| Users data model | partially_done | Initial Postgres schema added and embedded migration setup wired; runtime DB verification still pending |
| Auth flows | planned | |
| Subscriptions model | partially_done | Initial Postgres schema, integer money fields, and webhook-driven upsert path added; full billing lifecycle and live DB verification still pending |
| Templates catalog | partially_done | Approved template catalog, migration-backed seeding, and `GET /api/v1/templates` added with tests; live Postgres verification still pending |
| Sites model | partially_done | Initial schema plus create/list persistence contracts and DB-backed setup path added; site creation now persists records through application service |
| Domains model | partially_done | Initial schema added and migrated by setup path; no domain workflows yet |
| Provision jobs model | partially_done | Initial schema added and migrated by setup path; initial job creation and pending-job listing are wired, but no execution/update loop yet |
| Audit events model | partially_done | Initial schema added and migrated by setup path; site creation and Stripe webhook audit writes are wired, but broader event coverage is missing |

## Provisioning MVP

| Feature | Status | Notes |
| --- | --- | --- |
| Create site API | partially_done | `POST /api/v1/sites` and `GET /api/v1/sites` added with validation and tests; create flow now requires an active subscription, persists site, initial provision job, and audit event, but no Cloudflare provisioning execution handoff yet |
| Stripe webhook ingestion | partially_done | `POST /webhooks/stripe` accepts/parses events, records audit entries, and upserts subscription state for supported subscription events; signature verification is not wired |
| Provisioning job runner | partially_done | Worker/application can list pending jobs and transition them through running/succeeded/failed in tests, but actual Cloudflare provisioning execution is not implemented |
| Cloudflare adapter | planned | |
| Subdomain provisioning | planned | |
| Retry failed provisioning | planned | |

## Domain And Portability

| Feature | Status | Notes |
| --- | --- | --- |
| Custom domain onboarding | planned | |
| Backup flow | planned | |
| Export flow | planned | |

## Admin And Hardening

| Feature | Status | Notes |
| --- | --- | --- |
| Support/admin console basics | planned | |
| Observability baseline | planned | |
| Smoke tests | planned | |
