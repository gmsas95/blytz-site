---
type: overview
title: North Star
resource: blytz-site
description: "Blytz.site is a one-click EmDash deployment platform."
tags: [canonical, cloudflare, go, product]
updated: 2026-06-18
---

# North Star

## Product Identity

Blytz.site is a one-click EmDash deployment platform.

The correct analogy is:

- Hostinger : WordPress
- Blytz.site : EmDash

Blytz is the hosting/control plane.
EmDash is the deployed customer runtime.

## Customer Promise

For a non-technical customer, Blytz should remove the infrastructure work involved in getting an EmDash site online.

The core promise is:

- choose a plan
- choose a template
- choose a subdomain
- pay
- receive a working EmDash site with admin access

## What Blytz Must Own

- account and billing flows
- infrastructure provisioning
- subdomain routing
- custom domain onboarding flow
- status visibility
- backups and exports
- support/admin tools for platform operations

## What Blytz Must Not Become

- a web development agency
- a managed website operations team
- a curated plugin marketplace business for MVP
- a fork of EmDash

## Primary Buyer

- SMEs and creators who want a site online quickly
- they value simplicity, price, portability, and not dealing with infra

## Operating Model

- Blytz provides the hosting platform
- customers manage their site content and runtime configuration after handoff
- Blytz supports the platform, not every site-level customization decision

## Global Direction

Malaysia-first is fine for launch positioning.
The platform should still be designed so it can expand globally without architectural rework.

That means:

- generic country/currency modeling where possible
- generic domain onboarding flows
- globally reusable provisioning logic
- explicit awareness of Cloudflare account and plan limits
