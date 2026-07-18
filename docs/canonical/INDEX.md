---
type: guide
title: Canonical Docs Index
resource: blytz-site
description: "This directory is the single source of truth for Blytz.site product and platform contracts."
tags: [canonical, go]
updated: 2026-06-18
---

# Canonical Docs Index

This directory is the single source of truth for Blytz.site product and platform contracts.

If a root-level doc and a canonical doc disagree, the canonical doc wins.

## Reading Order

1. `NORTH_STAR.md`
2. `MVP_SPEC.md`
3. `BOUNDARIES.md`
4. `PLUGIN_POLICY.md`
5. `API_CONTRACT.md`
6. `DATA_MODEL.md`

## Document Roles

- `NORTH_STAR.md` - what Blytz.site is and is not
- `MVP_SPEC.md` - what the first real product must include
- `BOUNDARIES.md` - ownership, support, and operating boundaries
- `PLUGIN_POLICY.md` - plugin policy for Blytz-hosted EmDash sites
- `API_CONTRACT.md` - required platform API surface
- `DATA_MODEL.md` - data model, states, and lifecycle contracts

## Update Rule

Update these docs whenever you change:

- product scope
- support boundary
- plugin policy
- lifecycle states
- API behavior
- core platform data model
