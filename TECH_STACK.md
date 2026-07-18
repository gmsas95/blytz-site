---
type: architecture
title: Blytz.site Tech Stack
resource: blytz-site
description: "Recommended stack for the Blytz.site MVP."
tags: [architecture, cloudflare, d1, go, nextjs, postgresql, r2, redis, stripe, tailwind, typescript, workers]
updated: 2026-06-18
---

# Blytz.site Tech Stack

Recommended stack for the Blytz.site MVP.

## Source Of Truth

For product and contract decisions, read:

- `docs/canonical/NORTH_STAR.md`
- `docs/canonical/MVP_SPEC.md`
- `docs/canonical/API_CONTRACT.md`
- `docs/canonical/DATA_MODEL.md`

This file focuses on implementation stack and repo shape.

## Core Stack Decision

Use a split model:

- `Next.js` for the Blytz frontend
- `Go` for the Blytz control-plane backend
- `Postgres` for Blytz platform state
- `EmDash` remains the provisioned customer runtime on Cloudflare

Do not force Blytz to use the same language as EmDash.

## Frontend

- Next.js 15 App Router
- TypeScript
- Tailwind CSS
- shadcn/ui for dashboard/admin primitives

The frontend should focus on:

- signup/login
- create site
- choose template
- choose subdomain
- manage subscription
- manage custom domain
- trigger export
- view provisioning status

## Backend

- Go 1.22+
- standard library first
- Chi if a router is needed beyond stdlib mux
- focused dependencies only

The backend owns:

- auth/session API
- Stripe webhooks
- provisioning orchestration
- Cloudflare API integration
- domain onboarding state
- backup/export jobs
- admin/support endpoints

Recommended dependency posture:

- prefer standard library HTTP, context, json, sync, and testing primitives first
- prefer `pgx` for Postgres access
- prefer OpenTelemetry for tracing/metrics if instrumentation is added
- prefer mature logging packages only if stdlib logging becomes insufficient
- prefer small explicit worker/retry code over importing a heavy orchestration framework too early
- prefer DDD-friendly libraries and layouts that do not force business logic into framework-specific handlers

## Backend Architecture Shape

The Go backend should follow practical DDD boundaries:

- `domain` for business entities, policies, invariants, and contracts
- `application` for use cases and orchestration
- `infrastructure` for implementations that talk to Postgres, Stripe, Cloudflare, email, and background execution
- `interfaces` for HTTP and worker transport concerns

This is not ceremony for its own sake. It is how Blytz keeps provisioning, billing, and lifecycle logic modular and maintainable as the control plane grows.

## Platform Database

- PostgreSQL 15+
- explicit SQL migrations

Use Postgres as the platform source of truth for:

- users
- subscriptions
- sites
- domains
- jobs
- audit events
- backups/exports
- template/version metadata

## Job Execution

Start simple.

Recommended first step:

- Go worker process backed by Postgres job state

Add a separate queue only when throughput or operational constraints justify it.

## Customer Runtime

Per customer:

- one Cloudflare Worker
- one D1 database
- one R2 bucket

This runtime is a provisioned EmDash instance from an approved template or artifact.

## EmDash Layer

- track upstream EmDash version explicitly
- provision from approved EmDash templates such as blog, marketing, or portfolio
- persist template/version metadata in the Blytz platform
- prefer first-party templates for MVP
- do not require Blytz-side plugin management to launch

Important EmDash constraint:

- Dynamic Workers are required for sandboxed plugin execution on Cloudflare
- Blytz can rely on EmDash + Cloudflare for sandbox enforcement, but not for support policy or platform ownership

## Billing And Email

- Stripe Checkout for initial purchase
- Stripe Billing for recurring subscriptions
- Stripe webhooks processed asynchronously and idempotently
- Resend for onboarding, admin URL delivery, and operational notifications

## Observability

- Sentry for application errors
- structured logs
- metrics for webhook failures, job failures, and provisioning duration

## Recommended Repo Shape

```text
frontend/
backend/
  cmd/
  internal/
    domain/
    application/
    infrastructure/
    interfaces/
  migrations/
docs/
  canonical/
```

## Avoid For MVP

- coupling Blytz business logic into EmDash runtime code
- direct provisioning from Stripe webhook request threads
- Kubernetes
- Redis unless proved necessary
- a Blytz-managed plugin marketplace
- anything that blurs the platform/support boundary promised in canonical docs
