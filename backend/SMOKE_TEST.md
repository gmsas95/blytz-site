---
type: guide
title: Backend Smoke Test
resource: blytz-site
description: "This is the shortest path to verify whether Blytz can hit Cloudflare and attempt the provisioning flow."
tags: [cloudflare, d1, go, postgresql, r2, stripe, testing]
updated: 2026-06-18
---

# Backend Smoke Test

This is the shortest path to verify whether Blytz can hit Cloudflare and attempt the provisioning flow.

## Goal

Prove that the current control-plane backend can:

1. boot with Postgres
2. accept a Stripe-style subscription event
3. create a site + provisioning job
4. run the worker/smoke deploy command
5. attempt real Cloudflare resource creation

Important:

- the provisioning flow is still intentionally incomplete
- the expected current behavior is that early Cloudflare steps may succeed, but the job should still stop before full EmDash deployment
- this is a smoke test for provider integration, not full MVP acceptance

## Required Environment

Copy `backend/.env.example` values into your shell or env loader.

Minimum required:

- `DATABASE_URL`
- `CLOUDFLARE_API_TOKEN`
- `CLOUDFLARE_ACCOUNT_ID`
- `CLOUDFLARE_ZONE_ID`
- `BASE_DOMAIN`

## Recommended Local Postgres

Use any local Postgres you already trust.

Example DSN:

```bash
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/blytz_site?sslmode=disable'
```

## Step 1: Seed A Subscription Through Webhook Path

Start the API:

```bash
cd backend && go run ./cmd/api
```

In another shell, post a test subscription webhook.

If `STRIPE_WEBHOOK_SECRET` is empty in development/test mode, signature verification is permissive.

```bash
curl -X POST http://localhost:8080/webhooks/stripe \
  -H 'Content-Type: application/json' \
  -d '{
    "id":"evt_seed_1",
    "type":"customer.subscription.created",
    "data":{"object":{
      "id":"sub_seed_1",
      "customer":"cus_seed_1",
      "status":"active",
      "current_period_start":1710000000,
      "current_period_end":1712592000,
      "cancel_at_period_end":false,
      "metadata":{"plan_code":"creator","user_id":"user_seed_1"},
      "items":{"data":[{"price":{"currency":"myr","unit_amount":4900}}]}
    }}
  }'
```

## Step 2: Create A Site

```bash
curl -X POST http://localhost:8080/api/v1/sites \
  -H 'Content-Type: application/json' \
  -d '{
    "name":"Smoke Site",
    "slug":"smoke-site",
    "template_code":"marketing",
    "plan_code":"creator",
    "subscription_id":"sub_seed_1"
  }'
```

This should create:

- site row
- provision job row
- audit event

## Step 3: Run The Worker Smoke Deploy

```bash
cd backend && go run ./cmd/smoke-deploy
```

Current expected outcome:

- worker attempts Cloudflare resource creation using the configured account
- job may progress through Worker/D1/R2/route steps
- job should still fail before full EmDash deployment is complete

## Step 4: Inspect Results

Use existing admin endpoints:

```bash
curl http://localhost:8080/api/v1/admin/jobs
curl http://localhost:8080/api/v1/admin/audit-events
curl http://localhost:8080/api/v1/sites
```

## Current Success Criteria

Treat the smoke test as useful if all of these are true:

1. API starts successfully against Postgres
2. webhook request is accepted
3. site creation is accepted and returns a provision job
4. worker can run without crashing
5. Cloudflare API requests are actually attempted
6. job/audit visibility reflects what happened

Do not treat this smoke test as proof of full MVP readiness yet.
