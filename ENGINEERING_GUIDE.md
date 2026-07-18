---
type: guide
title: Engineering Guide
resource: blytz-site
description: "This is the canonical engineering workflow guide for Blytz.site."
tags: [cloudflare, go, guide, postgresql, stripe, workers]
updated: 2026-06-18
---

# Engineering Guide

This is the canonical engineering workflow guide for Blytz.site.

## Purpose

Blytz.site should be built like a managed hosting control plane for EmDash.

Think:

- Blytz is the Hostinger-like platform
- EmDash is the WordPress-like customer runtime

The product succeeds if it makes EmDash easy to provision, bill, operate, and export without turning Blytz into a web agency.

## Read First

1. `docs/canonical/INDEX.md`
2. `docs/canonical/NORTH_STAR.md`
3. `docs/canonical/MVP_SPEC.md`
4. `docs/canonical/BOUNDARIES.md`
5. `docs/canonical/PLUGIN_POLICY.md`
6. `docs/canonical/API_CONTRACT.md`
7. `docs/canonical/DATA_MODEL.md`
8. `docs/implementation/ROADMAP.md`
9. `docs/implementation/FEATURE_CHECKLIST.md`

## Working Principles

### 1. Keep the platform/runtime split clear

- Blytz control plane owns accounts, billing, jobs, support state, backups, exports, and provisioning
- customer EmDash runtimes own content serving and CMS behavior
- do not push Blytz business logic into customer EmDash instances unless there is no cleaner control-plane boundary

### 2. Build the hosting platform first

- provisioning reliability matters more than advanced site features
- lifecycle state matters more than dashboard polish
- support/admin tooling matters more than marketplace features

### 3. Stay close to upstream EmDash

- Blytz should provision supported EmDash templates and runtime shapes, not fork core EmDash behavior prematurely
- favor configuration, packaging, and deployment wrappers over deep EmDash divergence
- if Blytz needs custom patches to EmDash, track them explicitly so upgrades remain possible

### 4. Prefer battle-tested Go components

- start with the Go standard library where it is sufficient
- when adding dependencies, prefer mature, widely used packages with strong maintenance and operational history
- good examples include `pgx` for Postgres, OpenTelemetry for instrumentation, and established logging/transport packages from mature ecosystems like Uber when they clearly fit
- avoid layering multiple overlapping frameworks for routing, DI, config, logging, jobs, and retries without a concrete need
- for worker/job orchestration, prefer small explicit building blocks inspired by proven systems rather than copying Kubernetes complexity into the product
- avoid inventing custom framework-like snippets, helpers, or architectural conventions when a well-known production pattern already solves the problem
- prefer code structures that another experienced Go engineer would immediately recognize

### 5. Follow DDD in the backend

Use a practical DDD-style structure for the Blytz control plane:

- `domain` contains entities, value objects, repository interfaces, policies, and lifecycle rules
- `application` contains use cases, commands, queries, and orchestration across repositories/adapters
- `infrastructure` contains database adapters, Stripe clients, Cloudflare clients, email providers, job runners, and migrations
- `interfaces` contains HTTP handlers, request/response mapping, background worker entrypoints, and transport wiring

Rules:

- domain code must not depend on HTTP, SQL drivers, or vendor SDKs
- application code coordinates work but should not contain low-level transport or persistence details
- infrastructure implements interfaces defined closer to the domain/application layers
- interfaces translate transport concerns into application inputs/outputs

### 6. Provisioning is a workflow, not a request handler

- payment success does not mean site ready yet
- Stripe webhook handlers should validate, persist intent, and enqueue work
- provisioning runs asynchronously with explicit status transitions
- failures need retry-safe behavior and operator visibility

### 7. Keep support boundaries explicit in product design

- Blytz supports infrastructure and provisioning
- Blytz does not implicitly support arbitrary customer CMS/plugin customization
- flows, copy, and dashboard surfaces should reinforce that boundary

### 8. Treat portability as a real product contract

- export format must be deterministic
- backups and exports must be testable
- do not ship features that make export incomplete or ambiguous

### 9. Track progress with real completion criteria

- every meaningful feature must be represented in `docs/implementation/FEATURE_CHECKLIST.md`
- roadmap sequencing belongs in `docs/implementation/ROADMAP.md`
- a feature is only `done` when code, tests, and verification are complete
- incomplete wiring or missing tests means `partially_done`, not `done`

## Required Workflow For Code Changes

### 1. Understand the surface area first

Before changing code:

- identify whether the change touches auth, billing, provisioning, domains, exports, backups, support tooling, or customer runtime generation
- identify whether it changes the platform/customer ownership boundary
- read the relevant UI, API, worker, job, and Cloudflare integration code
- check tests around the affected flow
- update the matching canonical spec if the behavior contract changes
- update the implementation checklist before and after the work

### 2. Follow clear architecture boundaries

Recommended ownership:

- `frontend/` - marketing site and dashboard UI
- `backend/` - Go API, webhook handlers, provisioning workers, admin/support endpoints
- `backend/internal/domain/` - lifecycle, plan, export, and naming rules
- `backend/internal/application/` - orchestration and use cases
- `backend/internal/infrastructure/cloudflare/` - Cloudflare API adapters
- `backend/internal/infrastructure/stripe/` - Stripe integration
- `backend/internal/infrastructure/persistence/` - Postgres repositories and migrations
- `backend/internal/interfaces/` - HTTP handlers and worker entrypoints

If code does not clearly fit one of these layers, stop and place it deliberately rather than introducing a catch-all abstraction.

### 3. Backend rules

- validate at the boundary
- keep lifecycle decisions in domain/application code
- isolate provider calls behind adapters
- keep idempotency and retry behavior explicit
- avoid coupling route handlers directly to Cloudflare or Stripe SDK details
- prefer standard library HTTP, context, and concurrency primitives unless a library provides a clear operational advantage
- prefer explicit packages over magic dependency injection or large framework conventions
- choose logging, metrics, tracing, retries, and DB access libraries with a strong production track record

### 4. Frontend rules

- use server-rendered pages where possible
- treat platform state as server-owned truth
- do not invent client-side lifecycle state machines that diverge from backend state
- keep dashboard UX focused on deployment, billing, domains, exports, and status

### 5. Money and plan rules

- never use floating-point values for persisted money calculations
- store money in minor units
- use integer money values only, for example `int64` in Go and integer columns in Postgres
- keep currency codes separate from amount fields
- prefer explicit field names like `amount_minor`, `unit_price_minor`, `subtotal_minor`, and `total_minor`
- keep plan limits explicit and versioned
- treat Stripe event handling, provisioning entitlement, and refunds as money-critical flows

### 6. Provisioning rules

- every site needs a durable lifecycle state
- every long-running step needs an audit trail
- use compensating actions for partial failure where possible
- resource names must be deterministic and collision-safe
- site creation should start from an approved EmDash template or prebuilt artifact
- keep the provisioning contract explicit: template version, EmDash version, plugin support mode, and bindings layout

### 7. Plugin rules

- design for a Hostinger-style plugin policy, not a curated managed-plugin marketplace at MVP
- Blytz may expose plugin support, but does not own plugin compatibility for arbitrary third-party installs
- Blytz can still block abusive or platform-destabilizing behavior

### 8. Documentation rules

- `docs/canonical/*` is the single source of truth for product and platform contracts
- `docs/implementation/*` is the single source of truth for implementation sequencing and feature completion state
- root docs summarize and route to canonical docs
- if a product boundary or lifecycle changes, update canonical docs first
- if implementation scope or status changes, update implementation docs in the same change

### 9. Dependency rules

- every new backend dependency should have a clear reason to exist
- prefer one proven library per problem area instead of multiple partially overlapping ones
- if a simpler standard-library solution is enough, use it
- if choosing a third-party package, prefer one with strong long-term adoption in infrastructure/backend systems
- if an existing widely adopted code pattern can solve the problem cleanly, prefer that over inventing a Blytz-specific pattern

## Minimum Validation Before Shipping

```bash
cd backend && go test ./...
cd frontend && npm test
```

Also validate manually when touching critical flows:

- signup/login
- Stripe checkout and webhook path
- template selection and site creation flow
- subdomain provisioning
- custom domain verification
- export generation
- backup restore rehearsal

## Change Hygiene

- do not commit generated build artifacts
- do not commit secrets
- keep docs aligned with the code, especially around provisioning, exports, support boundaries, and implementation status
