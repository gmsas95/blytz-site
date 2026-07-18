---
type: plan
title: Implementation Roadmap
resource: blytz-site
description: "This document is the sequencing source of truth for building Blytz.site."
tags: [cloudflare, implementation, planning, stripe]
updated: 2026-06-18
---

# Implementation Roadmap

This document is the sequencing source of truth for building Blytz.site.

## Completion Rule

A feature moves to `done` only after:

1. implementation is wired end-to-end
2. unit/integration tests are added or updated
3. required manual verification is completed
4. `FEATURE_CHECKLIST.md` is updated in the same change

If any of the above is missing, use `partially_done` instead of `done`.

## Status Values

- `planned`
- `in_progress`
- `partially_done`
- `done`

## Phase 0: Foundation

Status: `in_progress`

1. project scaffold
2. implementation tracking system
3. backend baseline
4. frontend baseline
5. local developer workflow

## Phase 1: Platform Core

Status: `planned`

1. users and auth
2. subscriptions and billing state
3. templates catalog
4. sites and domains data model
5. job system and audit events

## Phase 2: Provisioning MVP

Status: `planned`

1. create site API
2. Stripe webhook to job handoff
3. Cloudflare adapter
4. subdomain provisioning
5. provisioning status visibility
6. retry flow for failed jobs

## Phase 3: Domain And Portability

Status: `planned`

1. custom domain onboarding
2. backup metadata and execution
3. export flow
4. restore rehearsal path

## Phase 4: Admin And Hardening

Status: `planned`

1. support/admin console basics
2. observability and error reporting
3. rollout verification and smoke tests
4. launch-readiness pass

## Current Session Focus

1. scaffold repo structure
2. add tracking docs and completion rules
3. add runnable backend baseline
4. add frontend baseline
