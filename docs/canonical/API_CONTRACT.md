---
type: api_contract
title: API Contract
resource: blytz-site
description: "This is the minimum required Blytz control-plane API surface for MVP."
tags: [api, canonical, stripe]
updated: 2026-06-18
---

# API Contract

This is the minimum required Blytz control-plane API surface for MVP.

## Auth

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/logout`
- `POST /api/v1/auth/forgot-password`
- `POST /api/v1/auth/reset-password`
- `GET /api/v1/me`

## Billing

- `POST /api/v1/billing/checkout-session`
- `GET /api/v1/billing/subscription`
- `POST /api/v1/billing/cancel`
- `POST /webhooks/stripe`

## Templates

- `GET /api/v1/templates`
- `GET /api/v1/templates/:code`

## Sites

- `POST /api/v1/sites`
- `GET /api/v1/sites`
- `GET /api/v1/sites/:id`
- `POST /api/v1/sites/:id/retry-provision`
- `POST /api/v1/sites/:id/delete`

## Domains

- `POST /api/v1/sites/:id/domains`
- `GET /api/v1/sites/:id/domains`
- `POST /api/v1/sites/:id/domains/:domainId/verify`
- `POST /api/v1/sites/:id/domains/:domainId/make-primary`
- `DELETE /api/v1/sites/:id/domains/:domainId`

## Backups And Exports

- `GET /api/v1/sites/:id/backups`
- `POST /api/v1/sites/:id/exports`
- `GET /api/v1/sites/:id/exports`
- `GET /api/v1/exports/:exportId/download`

## Admin And Support

- `GET /api/v1/admin/sites`
- `GET /api/v1/admin/users`
- `GET /api/v1/admin/jobs`
- `POST /api/v1/admin/jobs/:id/retry`
- `GET /api/v1/admin/audit-events`

## Required Request Shapes

### Create Site

```json
{
  "name": "Kedai Nur",
  "slug": "kedai-nur",
  "template_code": "marketing",
  "plan_code": "creator",
  "subscription_id": "sub_123"
}
```

### Add Custom Domain

```json
{
  "hostname": "kedainur.com"
}
```

### Retry Provision

```json
{
  "reason": "manual_retry_after_cf_timeout"
}
```

### Template Model

```json
{
  "code": "marketing",
  "name": "Marketing",
  "description": "Landing page for services and small businesses",
  "emdash_version": "0.1.x",
  "template_version": "1.0.0",
  "preview_image_url": "https://example.com/template.jpg",
  "features": ["hero", "pricing", "faq", "contact"]
}
```

## API Design Rules

- platform APIs describe Blytz state, not internal EmDash APIs
- site lifecycle state returned by API must match the canonical lifecycle in `DATA_MODEL.md`
- site creation must be gated by valid billing entitlement, not just a requested plan code
- route handlers must remain thin; orchestration belongs in application/domain layers
