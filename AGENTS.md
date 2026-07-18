## Global Standards
The rules in `~/.config/opencode/AGENTS.md` apply to all sessions.
These global rules (Verify-After-Complete, Diagnose-First, Plan-First, OKF Documentation Standard) are MANDATORY
and take precedence over any conflicting project-level instructions.

# Blytz.site - Agent Guide

> Tech baseline: Next.js + Go + Postgres + Stripe + Cloudflare API + EmDash

## First Step For Every Meaningful Session

Before planning, coding, or making architecture assumptions:

1. Read `docs/canonical/INDEX.md`
2. Read `ENGINEERING_GUIDE.md`
3. Read `IMPLEMENTATION_STATUS.md`
4. Read `docs/implementation/ROADMAP.md`
5. Read `docs/implementation/FEATURE_CHECKLIST.md`
6. Read `TECH_STACK.md` if the task affects framework, deployment model, or package choices
7. Read the relevant canonical spec in `docs/canonical/`

## Core Rules

1. Preserve the control-plane/runtime split
   - Blytz is the platform
   - EmDash is the provisioned customer runtime
   - do not blur the two into one codebase or one runtime model without a strong reason

2. Keep the platform stack explicit
   - frontend/dashboard is Next.js
   - backend/control plane is Go
   - platform state lives in Postgres
   - do not introduce extra services unless a real bottleneck appears

3. Stripe and provisioning must be idempotent
   - webhook handlers verify and enqueue
   - long-running provisioning never happens inline in the webhook request
   - retries must be safe

4. Keep Cloudflare integration behind a clear boundary
   - Cloudflare API clients, resource naming, retries, and compensating actions belong in dedicated modules
   - UI code should not know Cloudflare implementation details

5. Treat EmDash as the hosted product, not a place for Blytz business logic
   - Blytz provisions and manages EmDash instances
   - prefer template-based provisioning over custom generated site assembly
   - keep upstream compatibility in mind before inventing Blytz-specific runtime behavior

6. Follow the Hostinger-style operating model
   - Blytz is responsible for deployment and infrastructure plumbing
   - customers are responsible for their EmDash configuration, content, themes, and plugins after handoff
   - do not accidentally design Blytz as a managed web agency product

7. Use explicit migrations and rollout checks
   - treat shared environments as migration-driven
   - verify live state after deploys and after provisioning actions

8. Model money safely
   - never use `float64`, `float32`, or other floating-point types for money values
   - represent money as integer minor units such as cents or sen
   - name money fields explicitly, for example `amount_minor`, `price_minor`, or `total_minor`
   - keep currency code separate from numeric money amounts

9. Prefer battle-tested Go libraries and patterns
   - default to the Go standard library first
   - when a library is needed, prefer widely adopted production packages over niche abstractions
   - prefer proven packages from maintainers like Uber, OpenTelemetry, pgx, or similarly mature ecosystems when they fit the problem
   - for concurrency, workers, retries, and orchestration, prefer simple proven patterns similar to what large infrastructure projects use rather than inventing custom frameworks
   - do not add trendy Go frameworks or orchestration systems without a concrete need
   - do not invent custom infrastructure patterns, snippets, or helper frameworks when a well-known proven approach already exists
   - prefer implementations and structural patterns that are recognizable to experienced Go engineers and widely used in production systems

10. Track implementation progress continuously
   - every meaningful feature must be added to `docs/implementation/FEATURE_CHECKLIST.md` before implementation starts
   - every implementation session should align with `docs/implementation/ROADMAP.md`
   - keep status accurate: `planned`, `in_progress`, `partially_done`, `done`
   - do not mark a feature `done` until implementation and required tests are complete

11. No fake completion
   - stubs, placeholders, and mock-only flows are not complete features
   - if a feature lacks persistence, wiring, tests, or runtime verification, mark it `partially_done`
   - completion requires code, tests, and verification notes

## Canonical Working Guides

- `docs/canonical/INDEX.md`
- `ENGINEERING_GUIDE.md`
- `IMPLEMENTATION_STATUS.md`
- `docs/implementation/ROADMAP.md`
- `docs/implementation/FEATURE_CHECKLIST.md`
- `TECH_STACK.md`
- `DEPLOYMENT.md`
- `TESTING.md`

## Architecture Rule

Follow DDD-style boundaries in the Go backend:

- `domain` owns business rules, entities, value objects, and invariants
- `application` owns use cases and orchestration
- `infrastructure` owns external systems like Postgres, Stripe, Cloudflare, email, and queues
- `interfaces` owns HTTP handlers, worker entrypoints, and transport concerns

Do not collapse these layers into route handlers or persistence code.

## Working Rule

When in doubt, prefer the smallest design that still supports:

- isolated customer EmDash runtimes
- exportability
- safe retries
- observable provisioning
- clear support boundaries
- easy upstream EmDash upgrades
- accurate implementation tracking
