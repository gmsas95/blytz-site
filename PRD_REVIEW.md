---
type: guide
title: Blytz.site PRD Review
resource: blytz-site
description: "This document is now a concise review companion to the canonical docs in `docs/canonical/`."
tags: [cloudflare, go]
updated: 2026-06-18
---

# Blytz.site PRD Review

This document is now a concise review companion to the canonical docs in `docs/canonical/`.

## Core Conclusion

The strongest MVP is not a managed agency-style website service.

It is a Hostinger-style EmDash deployment platform:

- Blytz handles hosting infrastructure, billing, provisioning, domains, backups, and exports
- EmDash is the runtime customers use to manage their site
- customers manage their own site-level configuration after handoff

## Most Important Risks

1. Cloudflare account limits and cost model must be validated before pricing is locked.
2. Custom-domain onboarding must be explicitly scoped and documented.
3. Provisioning must be asynchronous and idempotent.
4. Support boundaries must be explicit so Blytz is not mistaken for a web agency.
5. Plugin policy must stay Hostinger-style, not slide into curated fully managed plugin support.

## Canonical Follow-Up Docs

Use these as the actual source of truth:

- `docs/canonical/NORTH_STAR.md`
- `docs/canonical/MVP_SPEC.md`
- `docs/canonical/BOUNDARIES.md`
- `docs/canonical/PLUGIN_POLICY.md`
- `docs/canonical/API_CONTRACT.md`
- `docs/canonical/DATA_MODEL.md`
