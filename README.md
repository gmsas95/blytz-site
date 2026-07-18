---
type: readme
title: Blytz.site
resource: blytz-site
description: "One-click EmDash deployment for SMEs and creators."
tags: [cloudflare, d1, go, nextjs, postgresql, r2, workers]
updated: 2026-06-18
---

# Blytz.site

One-click EmDash deployment for SMEs and creators.

## Project Shape

Blytz.site is a hosting/control plane for EmDash, similar to how a provider can offer one-click WordPress deployment.

- Blytz owns billing, provisioning, domains, backups, exports, and support tooling
- EmDash remains the customer runtime
- customers manage their EmDash site after handoff

## Start Here

Read these in order before meaningful work:

1. `docs/canonical/INDEX.md`
2. `ENGINEERING_GUIDE.md`
3. `IMPLEMENTATION_STATUS.md`
4. `TECH_STACK.md`
5. `AGENTS.md`

## Canonical Documentation

The single source of truth lives in `docs/canonical/`.

- `docs/canonical/INDEX.md` - index and reading order
- `docs/canonical/NORTH_STAR.md` - product identity and business boundary
- `docs/canonical/MVP_SPEC.md` - what MVP must and must not include
- `docs/canonical/BOUNDARIES.md` - platform, support, and ownership boundaries
- `docs/canonical/PLUGIN_POLICY.md` - Hostinger-style plugin policy
- `docs/canonical/API_CONTRACT.md` - required platform API surface
- `docs/canonical/DATA_MODEL.md` - required data model and lifecycle states

## Current Direction

- frontend: `Next.js`
- backend: `Go`
- platform state: `Postgres`
- customer runtime: `EmDash` on Cloudflare `Workers + D1 + R2`

## Current Status

Planning/bootstrap.

The current goal is to define the canonical MVP and then scaffold the control plane around it.
