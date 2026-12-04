# Roadmap

Build order for Roommah. Each phase ends with working, tested software. Feature scope comes from [features.md](features.md). Only **Core** and **Port** features appear here. **Decide** features wait for the user.

## Phase 0: Spike (1–2 weeks)

Prove Laravel for Go (beta) can carry the product before committing to it.

- One property, one unit type, two units, one rate plan.
- Book a stay through a form, post nightly charges, take a payment, show the folio.
- Inertia page with React, an authenticated user, a feature test per step.
- Check a copied Estatell React page (stay view or folio) renders with the Inertia v3 setup here.

**Exit:** the flow works end to end with tests. Write what broke or was missing in Laravel for Go into `docs/decisions.md`. If the beta blocks the flow, stop and talk to the user.

## Phase 1: Foundation

Platform, property, staff and the money base.

- Platform admins, settings, feature flags (01)
- Accounts: login, password reset, two-factor, set own password
- Properties, settings, seed defaults (02)
- Staff, invitations, roles and permissions, property groups (03)
- Catalogues: transaction codes, charge items, taxes, payment methods, room revenue (06)
- Routing with property codes, soft-delete rules, activity log

## Phase 2: Inventory and bookings

- Unit types, units, groups, blocks (05)
- Rate plans, daily rates and restrictions, rate calendar, length-of-stay discounts (08)
- Availability service (10)
- Guests, identity documents, privacy (11)
- Reservations: shape, form, page, summary, sources, change guests, remarks, change night price (12)
- Folio: lines, idempotent posting, page, invoice, void and reopen (13)
- Payments and refunds, Curlec online payments (14)
- Business dates and automatic nightly posting (20)

## Phase 3: Short-term-rental core

The reason Roommah exists.

- Channel manager via Channex: connections, mappings, ARI sync, booking ingestion, certification, Airbnb (21)
- Unit owners and owner portal (36)
- Owner statements and property costs (37)
- Door locks with TTLock passcodes (27)
- Online pre-check-in and registration cards (16)
- Concierge guest app (30)
- Stay view calendar, dashboard, timeline editing, operations (18)
- Cleaning turnovers (19)
- Guest emails and core notifications (04)
- Legal reports: police, non-national guests, tourism tax (22)

## Phase 4: Port the rest

In order of business value. Agree the order with the user.

- Onboarding wizard and go-live (17)
- Booking engine and microsite (29)
- Commission fees and payouts (30)
- E-invoice (31)
- Accounting journal push (26)
- AI assistant (35)
- Reports, charts, exports (22)
- Webhooks and API tokens (28, 32)
- Guest requests (25)
- Group mode (03)
- Platform extras: impersonation, demo properties, sign-in log, enquiries, partners (01)

## Phase 5: New short-term-rental features

From the "not in Estatell" list in [features.md](features.md), after the user confirms each one.

## Open decisions

Ask the user. Record each answer in `docs/decisions.md` and update [features.md](features.md).

1. Which **Decide** features are in scope? The big ones are city ledger, packages, POS, facilities, transportation, kiosks, beds and day use.
2. Which old system do Roommah customers move from? This decides whether the wastays import is needed.
3. Domain terms: confirm "unit" and "unit type" instead of room and room type.
4. Brand and design system: Roommah's own, or Estatell's?
5. Does Roommah share any data or login with Estatell, or is it fully separate?
