---
type: guide
title: Testing Guide
resource: blytz-site
description: "Use this guide as the minimum validation bar for Blytz.site."
tags: [cloudflare, go, stripe, testing]
updated: 2026-06-18
---

# Testing Guide

Use this guide as the minimum validation bar for Blytz.site.

## Canonical References

Feature and contract expectations come from:

- `docs/canonical/MVP_SPEC.md`
- `docs/canonical/API_CONTRACT.md`
- `docs/canonical/DATA_MODEL.md`

## Automated Baseline

For meaningful changes, run:

```bash
cd backend && go test ./...
cd frontend && npm test
```

## Critical Manual Checks

Before a meaningful staging/prod rollout, verify:

- new user can buy a plan
- webhook event is recorded exactly once
- site moves through lifecycle states correctly
- failed provisioning surfaces a useful operator error
- subdomain site is reachable and is a working EmDash instance
- custom domain instructions are accurate
- export artifact can be downloaded
- backup restore rehearsal still works

## Quality Rules

- do not call live Stripe or Cloudflare APIs in normal unit tests
- use deterministic fixtures for plan and lifecycle tests
- keep manual smoke tests short and repeatable
- add tests for every new lifecycle branch or retry behavior
