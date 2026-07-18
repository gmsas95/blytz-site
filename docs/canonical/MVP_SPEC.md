---
type: spec
title: MVP Spec
resource: blytz-site
description: "Launch the smallest Blytz.site that credibly delivers one-click EmDash deployment."
tags: [canonical, cloudflare, d1, go, r2, stripe]
updated: 2026-06-18
---

# MVP Spec

## Goal

Launch the smallest Blytz.site that credibly delivers one-click EmDash deployment.

## Must-Have Components

1. Marketing site
2. Auth and account system
3. Billing and subscriptions
4. Template catalog
5. Site creation flow
6. Provisioning job system
7. Cloudflare provisioning adapter
8. Subdomain hosting
9. Custom domain onboarding
10. Backup and export flow
11. Dashboard status pages
12. Admin/support console basics

## Must-Have Features

### Account And Billing

- sign up
- sign in
- view current plan
- Stripe checkout
- subscription state sync via webhook

### Site Creation

- choose from approved EmDash templates
- choose site name
- choose subdomain
- create site only when billing entitlement is valid

### Provisioning

- async provisioning job
- deterministic resource naming
- idempotent retries
- audit trail
- visible lifecycle state

### Hosting

- provision one Worker per site
- provision one D1 database per site
- provision one R2 bucket per site
- deploy EmDash template/artifact
- attach `*.blytz.site` subdomain route

### Domains

- custom domains for eligible plans
- clear DNS instructions
- verification state and SSL readiness state

### Backups And Export

- backup metadata and execution
- export job creation
- downloadable export artifact

### Support/Admin

- search users/sites
- inspect failed jobs
- retry provisioning
- inspect audit events

## Must-Not-Have For MVP

- Blytz-managed plugin marketplace
- arbitrary customer-uploaded plugin management in Blytz UI
- fully managed website operations
- bespoke web development services
- ecommerce suite
- AI features
- agency/reseller features

## Preferred Launch Shape

- 1 site per subscription
- 2 to 3 first-party EmDash templates
- payment before provisioning
- subdomain flow first, custom domain immediately after if tested

## Success Criteria

- a customer can pay and receive a working EmDash site without touching infrastructure
- failed provisioning is visible and retryable
- a customer can connect a custom domain with clear instructions
- a customer can export their site
