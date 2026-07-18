---
type: boundaries
title: Boundaries
resource: blytz-site
description: "Blytz is a deployment and hosting platform."
tags: [architecture, canonical, cloudflare, go]
updated: 2026-06-18
---

# Boundaries

## Product Boundary

Blytz is a deployment and hosting platform.
It is not a web agency.

## Blytz Owns

- account creation and authentication
- billing and subscription state
- provisioning and resource creation
- Cloudflare routing setup
- custom domain onboarding flow
- backup and export platform flows
- platform observability and admin/support tooling

## Customer Owns

- content entry and site editing inside EmDash
- template customization inside the supported runtime boundaries
- plugin choices inside EmDash
- site-level configuration after handoff
- business outcomes of their site

## Support Boundary

Standard Blytz support covers:

- account issues
- billing issues
- failed site provisioning
- domain onboarding guidance
- platform outage or platform-side defect
- export and backup platform issues

Standard Blytz support does not cover:

- custom site design work
- arbitrary theme/plugin debugging
- customer content strategy
- site editing done inside EmDash
- third-party plugin compatibility work

## Platform Stability Override

Blytz may restrict, suspend, or disable behavior that threatens:

- platform stability
- abuse prevention
- security posture
- Cloudflare account health

This includes problematic runtime behavior caused by customer configuration or plugins.
