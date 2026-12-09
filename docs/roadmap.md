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
| 4e | Reports, charts, exports, guest requests, group mode |
| 4f | Platform extras and partners |

Phase 4 ends with 4f. The former 4d moved to Phase 8.

## Order after Phase 4

Clone the reference product first. API and AI comes just before the kiosks, which need its tokens. A feature the reference product does not have goes to the last phase, marked (new suggested).

| Phase | Scope |
| --- | --- |
| 5 | Reservation and folio depth: rooms-on-books report, staff bulk create, discounts, bank accounts, code rename, group bookings, add-ons, payment schedule, derived rates, child prices, market segments, sales person, arrival import, routing rules, move, transfer and split charges, folio discounts, tax waivers, opening balances, held payments, guest matching and merge, sign-in sessions, notification types, scheduled jobs |
| 6 | City ledger and company portal: companies, AR invoices and credit notes, AR payments and allocation, credit control, agent payment schedule, company portal, payment proof, company billing sync |
| 7 | Hotel extras: dorm beds and bed bookings, meals, packages, day use |
| 8 | API and AI: outgoing webhooks, API tokens, idempotency keys for API writes, AI assistant (agent, tools, threads, usage cap, eval) |
| 9 | Kiosks and hardware, server side (decision 106): kiosk pairing and check-in, MyKad reader, eLock locks, Keyport card jobs. The client apps are in the backlog |
| 10 | Resort extras: transportation and boats, facilities and events. POS is in the backlog |
| 11 | (new suggested): Airbnb listing content, reviews and messages; iCal import and export; cleaner mobile app; security deposit hold and release; any other feature the reference product does not have. Build only after the user confirms each one |

## After Phase 10: finish the system

Do these before Phase 11. Then Roommah is complete as a system without the new suggested features.

1. **Feature sweep.** Go through every in-scope row in `docs/features.md` that is not marked Done (about 25, outside POS and the client apps). Mark rows that are already built, and build the rest.
2. **Dependency alerts.** Fix the Dependabot alerts on `main` (5 at last count: 4 high, 1 moderate).
3. **Staging.** Choose hosting, deploy to staging, and test every live integration with sandbox credentials: Curlec, Channex, TTLock, Bukku, MyInvois and OpenAI.
4. **Browser pass.** Check every staff, owner, guest and admin page in a browser.
5. **README.** Update the feature table and roadmap in `README.md` to match.

## Backlog

Known items to fix. Do not drop any of these.

**After all phases**

- POS: POS outlets, native POS and Loyverse. Paused so work stays on the core rental system.
- Client apps for Phase 9: the kiosk app, the Keyport agent and the MyKad desktop reader. Roommah itself comes first. Decide where they live when they start.

- Remove the 23 Estatell mentions in files, including AGENTS.md.

**Minor fixes**

- [x] A booker's email attaches to an existing guest with the same email. Match on more than the email, or ask staff. See [guest matching and merge](specs/guest-matching-and-merge.md).
- [x] A deposit can round to 0.00. Enforce a minimum, or skip the deposit step.
- [x] Neutralise spreadsheet formulas after leading spaces or tabs in `SanitizeCSVCell`.
- [x] Shared costs split by today's unit count, not the count in the statement period.

**Performance**

- Commission runs re-scan every stay that has a commission entry, so they slow down as data grows. Track a cursor or a dirty flag instead.
