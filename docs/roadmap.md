# Roadmap

Build order for Roommah. Each phase ends with working, tested software. Feature scope comes from [features.md](features.md). The roadmap includes the agreed feature scope.

## Phase 0: Spike (1–2 weeks)

Prove Laravel for Go (beta) can carry the product before committing to it.

- One property, one unit type, two units, one rate plan.
- Book a stay through a form, post nightly charges, take a payment, show the folio.
- Inertia page with React, an authenticated user, a feature test per step.
- Check that a stay or folio page renders with the Inertia v3 setup.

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

## Phase 4

| Phase | Scope |
| --- | --- |
| 4a | Onboarding and go-live |
| 4b | Booking engine and microsite with live Curlec checkout |
| 4c | Commission fees, e-invoice, accounting journal push |
| 4d | Webhooks, API tokens, AI assistant |
| 4e | Reports, charts, exports, guest requests, group mode |
| 4f | Platform extras and partners |
| 4g+ | Previously undecided features, including beds, meals, packages, day use, city ledger, POS, kiosks and MyKad |

## Phase 5

New short-term-rental features from [features.md](features.md) as the user confirms them.

## Backlog

Known items to fix. Do not drop any of these.

**After all phases**

- Remove the 23 Estatell mentions in files, including AGENTS.md.

**Minor fixes**

- A booker's email attaches to an existing guest with the same email. Match on more than the email, or ask staff.
- A deposit can round to 0.00. Enforce a minimum, or skip the deposit step.
- The CSV formula guard misses formulas after a leading space. 4E fixes this in `SanitizeCSVCell`.
- Shared costs split by today's unit count, not the count in the statement period.

**Performance**

- Commission runs re-scan every stay that has a commission entry, so they slow down as data grows. Track a cursor or a dirty flag instead.

**Only if needed**

- The `scripts/heavy` lock. Build it only if builders run in parallel again.
