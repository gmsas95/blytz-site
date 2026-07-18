---
type: policy
title: Plugin Policy
resource: blytz-site
description: "Use a Hostinger-style plugin policy."
tags: [canonical, cloudflare, go]
updated: 2026-06-18
---

# Plugin Policy

## Policy Model

Use a Hostinger-style plugin policy.

Blytz is not a curated plugin marketplace business for MVP.
Blytz is a platform that deploys EmDash sites.

## Core Position

- Blytz does not manually guarantee all third-party plugins
- Blytz does not provide standard support for arbitrary plugin compatibility issues
- Blytz may technically allow plugin support through EmDash where available
- Blytz can still block or restrict plugin behavior that threatens the platform

## Why This Model Fits

- pricing does not justify a fully managed plugin support model
- Blytz is not a web development agency
- EmDash and Cloudflare provide sandboxing/capability enforcement for supported plugin modes
- Blytz should focus on deployment, hosting, billing, domains, and portability

## Blytz Responsibilities

- provide a working EmDash runtime at handoff
- make the platform provisioning flow reliable
- keep platform-side support boundaries explicit
- enforce platform safety when a plugin or configuration threatens account health

## Customer Responsibilities

- evaluate plugin suitability for their site
- manage plugin-specific configuration inside EmDash
- accept that plugin-specific bugs may be outside Blytz standard support

## Blytz UI Policy For MVP

- do not build Blytz-side plugin install/update/remove workflows in the MVP dashboard
- do not build a Blytz plugin marketplace in MVP
- if plugin functionality exists inside EmDash, treat it as customer-managed runtime behavior

## Blytz Enforcement Rights

Blytz may restrict plugins or plugin-related behavior when it causes:

- abuse
- security risk
- excessive platform instability
- violation of plan/resource limits

## Export Expectation

Exports should include plugin metadata and version references where possible.
Exports do not need to guarantee Blytz-packaged copies of arbitrary third-party plugins.
