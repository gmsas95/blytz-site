---
type: plan
title: Feature Checklist
resource: blytz-site
description: "This document tracks feature completion state."
tags: [checklist, cloudflare, d1, go, implementation, postgresql, r2, stripe]
updated: 2026-06-18
---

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
| Sites model | partially_done | Initial schema plus create/list persistence contracts and DB-backed setup path added; provisioning can now persist Worker/D1/R2 resource identifiers back onto the site record |
| Domains model | partially_done | Initial schema added and migrated by setup path; no domain workflows yet |
| Provision jobs model | partially_done | Initial schema, job transitions, and `provision_job_steps` persistence are wired; early Cloudflare resource execution and site resource persistence are real, but full provisioning/update loop is still incomplete |
| Audit events model | partially_done | Initial schema added and migrated by setup path; site creation, Stripe webhook, and provisioning job transition audit writes are wired, but broader event coverage is missing |

## Provisioning MVP

| Feature | Status | Notes |
| --- | --- | --- |
| Create site API | partially_done | `POST /api/v1/sites` and `GET /api/v1/sites` added with validation and tests; create flow now requires an active subscription, persists site, initial provision job, and audit event, but no Cloudflare provisioning execution handoff yet |
| Stripe webhook ingestion | partially_done | `POST /webhooks/stripe` verifies signature when configured, accepts/parses events, records audit entries, and upserts subscription state for supported subscription events; full event coverage still missing |
| Provisioning job runner | partially_done | Worker/application can process pending jobs through an executor boundary, emit audit events, persist step records, persist site resource identifiers, and transition them through running/failed/succeeded in tests; full end-to-end provisioning is still incomplete |
| Cloudflare adapter | partially_done | Deterministic naming plus real Worker/D1/R2/route request shapes are implemented under `internal/infrastructure/cloudflare`; early provider calls update site resources, but full EmDash deployment and runtime verification are not done yet |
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
| Support/admin console basics | partially_done | `GET /api/v1/admin/jobs` and `GET /api/v1/admin/audit-events` added with tests; broader admin tooling is still missing |
| Observability baseline | planned | |
| Smoke tests | partially_done | Added `backend/SMOKE_TEST.md`, `.env.example`, and `cmd/smoke-deploy`; live Cloudflare/Postgres rehearsal still needs to be run manually |
