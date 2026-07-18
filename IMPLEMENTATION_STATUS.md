---
type: plan
title: Implementation Status
resource: blytz-site
description: "> Status: planning"
tags: [cloudflare, go, implementation, nextjs, postgresql, status, stripe]
updated: 2026-06-18
---

# Implementation Status

> Status: planning
> Last updated: 2026-04-02

## Purpose

This document is the high-level source of truth for current Blytz.site execution status.

Detailed planning and feature completion state live in:

- `docs/implementation/ROADMAP.md`
- `docs/implementation/FEATURE_CHECKLIST.md`

## Current Program State

Blytz.site is at the pre-build stage.

Completed:

- PRD captured
- product framing settled: Hostinger-style EmDash deployment platform
- canonical documentation baseline defined
- stack direction selected: Next.js + Go + Postgres for Blytz, EmDash on Cloudflare for customer sites
- implementation tracking rules established

Pending:

- repository scaffold
- auth implementation
- Stripe billing flow
- Cloudflare provisioning pipeline
- EmDash template packaging/versioning approach
- subdomain provisioning
- custom domain onboarding
- backups and exports
- admin dashboard UI
- support/admin tooling

## Current Priority

1. scaffold the frontend and backend repos
2. implement users, subscriptions, sites, domains, jobs, and audit schema
3. decide and codify the EmDash template/artifact provisioning contract
4. implement Stripe checkout plus webhook-to-job handoff
5. implement subdomain provisioning for one isolated EmDash site
6. add dashboard site status and failure visibility
7. add custom domain onboarding
8. add exports and daily backups
9. add support/admin console basics

## Working Rule For Fresh Sessions

Before meaningful work:

1. read `docs/canonical/INDEX.md`
2. read `ENGINEERING_GUIDE.md`
3. read this file
4. read `docs/implementation/ROADMAP.md`
5. read `docs/implementation/FEATURE_CHECKLIST.md`
6. read the matching canonical spec for the feature you are changing
