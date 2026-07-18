---
type: data_model
title: Data Model
resource: blytz-site
description: "This is the minimum required platform data model for MVP."
tags: [canonical, d1, data-model, r2, stripe]
updated: 2026-06-18
---

# Data Model

This is the minimum required platform data model for MVP.

## Core Tables

### users

- `id`
- `email`
- `password_hash` or auth provider fields
- `name`
- `country_code`
- `created_at`
- `updated_at`

### subscriptions

- `id`
- `user_id`
- `plan_code`
- `currency_code`
- `unit_price_minor`
- `stripe_customer_id`
- `stripe_subscription_id`
- `status`
- `current_period_start`
- `current_period_end`
- `cancel_at_period_end`
- `created_at`
- `updated_at`

### sites

- `id`
- `user_id`
- `subscription_id`
- `name`
- `slug`
- `template_code`
- `template_version`
- `emdash_version`
- `status`
- `site_url`
- `admin_url`
- `worker_name`
- `d1_database_id`
- `r2_bucket_name`
- `created_at`
- `updated_at`
- `ready_at`
- `failed_at`

### domains

- `id`
- `site_id`
- `hostname`
- `is_primary`
- `type`
- `status`
- `verification_token`
- `verification_method`
- `dns_target`
- `ssl_status`
- `created_at`
- `updated_at`
- `verified_at`

### provision_jobs

- `id`
- `site_id`
- `job_type`
- `status`
- `attempt_count`
- `max_attempts`
- `idempotency_key`
- `payload_json`
- `last_error`
- `created_at`
- `updated_at`
- `started_at`
- `finished_at`

### backup_runs

- `id`
- `site_id`
- `status`
- `backup_type`
- `artifact_path`
- `size_bytes`
- `started_at`
- `finished_at`
- `error_message`

### export_jobs

- `id`
- `site_id`
- `requested_by_user_id`
- `status`
- `artifact_path`
- `expires_at`
- `started_at`
- `finished_at`
- `error_message`

### audit_events

- `id`
- `actor_type`
- `actor_id`
- `entity_type`
- `entity_id`
- `action`
- `outcome`
- `summary`
- `metadata_json`
- `created_at`

### site_templates

- `code`
- `name`
- `description`
- `source_type`
- `artifact_ref`
- `emdash_version`
- `template_version`
- `is_active`

## Lifecycle States

### Site Lifecycle

- `requested`
- `payment_verified`
- `queued`
- `provisioning`
- `domain_pending`
- `ready`
- `failed`
- `suspended`
- `deleting`
- `deleted`

### Provision Job Lifecycle

- `pending`
- `running`
- `retrying`
- `succeeded`
- `failed`
- `cancelled`

### Domain Lifecycle

- `not_requested`
- `pending_verification`
- `verified`
- `ssl_pending`
- `active`
- `failed`

### Subscription Lifecycle

- `trialing`
- `active`
- `past_due`
- `cancelled`
- `incomplete`
- `incomplete_expired`

## Provisioning Step Record

Track provisioning steps at least conceptually, whether in a separate table or structured job metadata:

- `create_worker`
- `create_d1`
- `create_r2`
- `deploy_emdash`
- `bind_resources`
- `attach_route`
- `verify_site`
- `send_email`

## Design Rules

- lifecycle state names must be consistent across database, APIs, UI, and support tooling
- platform tables describe Blytz-owned state, not arbitrary EmDash internal state
- use audit events to explain operational history, not just final status
- never store money as floating-point values; use integer minor units plus a separate currency code
