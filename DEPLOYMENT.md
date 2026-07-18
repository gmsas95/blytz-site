---
type: guide
title: Deployment Guide
resource: blytz-site
description: "This document summarizes deployment behavior."
tags: [cloudflare, d1, deployment, go, nextjs, postgresql, r2, stripe]
updated: 2026-06-18
---

# Deployment Guide

This document summarizes deployment behavior.

For contractual behavior and lifecycle states, use:

- `docs/canonical/MVP_SPEC.md`
- `docs/canonical/API_CONTRACT.md`
- `docs/canonical/DATA_MODEL.md`

## Deployment Layers

1. shared Blytz control-plane deployment
2. per-customer EmDash site provisioning

## Shared Control Plane

The shared platform should include:

- Next.js frontend
- Go backend API
- Go worker/job processor
- Postgres database
- Stripe webhook endpoint
- email configuration
- EmDash template/artifact metadata

## Staging Rules

- use the same provisioning path as production
- use real or isolated Cloudflare test resources
- verify webhook delivery, job execution, and actual EmDash site creation

## Production Rules

- deploy from a known revision
- verify secrets and DB migrations before cutover
- keep provisioning and delete jobs observable
- rehearse one full paid flow before public pricing launch

## Provisioning Verification

For each successful provisioning run, confirm:

- Worker exists
- D1 database exists and is bound correctly
- R2 bucket exists and is bound correctly
- expected EmDash template/artifact is deployed
- subdomain route resolves
- site returns a healthy response
- EmDash admin route is reachable
- admin URL was generated and delivered
- audit event was recorded

## Backup And Export Verification

Before launch and after major changes, rehearse:

- one backup run against a real test site
- one export creation
- one restore into a fresh EmDash test runtime
