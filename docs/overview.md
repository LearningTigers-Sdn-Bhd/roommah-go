# Roommah overview

## What Roommah is

Roommah is a property management system for short-term rentals: Airbnb hosts, homestays, serviced apartments and vacation rentals, and the management companies that run many units for many owners. It targets Malaysia and Southeast Asia first.

The company split its products by sector:

| Product | Sector | Stack |
| --- | --- | --- |
| [Estatell](../../estatell/estatell) | Hotels, hostels, resorts | Laravel PHP 13, Inertia, React |
| Roommah | Airbnb and short-term rentals | Laravel for Go, Inertia, React |

Roommah starts from Estatell's feature set. It ports features, not code. See [features.md](features.md) for the full list and the scope of each one.

## How short-term rentals differ from hotels

These differences shape which Estatell features change. Confirm each with the user before you design around it.

- **Units, not rooms.** A listing is usually a whole apartment or house, often with one owner per unit.
- **Owners and payouts are core.** Management companies share revenue with owners and send monthly statements.
- **Channels lead.** Most bookings come from Airbnb and Booking.com, not walk-ins.
- **No front desk.** Guests check in themselves with door PINs, a guest app and messages.
- **Cleaning turnovers, not daily housekeeping.** The job is cleaning between stays.
- **Night audit is lighter.** There is often no overnight staff.

## Stack

- Go 1.27, Laravel for Go (`go.laravel.com`)
- Inertia v3, React 19, TypeScript, Tailwind CSS 4, Vite Plus (`vp`)
- PostgreSQL, Redis
- Framework docs ship with the module. Find them with `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`.

Laravel for Go is in beta. Its APIs may change before 1.0. Always read the installed docs. Never guess APIs from Laravel PHP.

## Architecture rules

The rules are in [AGENTS.md](../AGENTS.md#architecture-rules). The short version: scope by property, immutable ledger, idempotent postings, decimal money, store data once.

## What to avoid

Lessons from wastays (the Rails app before Estatell). Each one cost real maintenance time. Estatell's full list is in `../estatell/estatell/docs/overview.md`.

### Database

- Copied data: guest identity stored in several tables. Store it once and reference it.
- Copied labels: room-number strings next to `room_id`. Use the foreign key only.
- jsonb for structured data. Use tables and columns.
- Stored derived amounts (`paid_amount`, `outstanding_amount`). Calculate from the ledger.
- Local copies of external state (rates sent to a channel). Calculate when sending.
- Wide tables (101-column bookings). Split into focused tables.
- One sequence table per document type. Use one `document_sequences` table.
- Free-string statuses. Use typed enums.
- Stored third-party passwords. Never.
- Base64 files in text columns. Store files on disk or S3.

### Code

- God models, handlers and services. Keep packages small and focused by domain.
- Mode branches (`if pricing == "per_person"`) spread through the code. Use one type per strategy.
- Repair jobs that exist because postings were not idempotent. Make postings idempotent from the start.
- Parallel legacy paths behind environment flags.
- Separate forms for onboarding and settings. Use one form component.

### Product

- Onboarding order: property, units, prices, payments, check-in. Accounting comes last.
- Checks that need a person at 2 AM. Resolve by policy and fix problems during the day.
- Practice or training modes that need resets. Use a separate demo environment.

## Related repos

| Repo | What it is | Relevant to Roommah? |
| --- | --- | --- |
| `../estatell/estatell` | Hotel PMS, the feature reference | Yes, for every feature |
| `../estatell/estatell-kiosk` | Rust/Tauri self-check-in kiosk app | Only if Roommah offers lobby kiosks |
| `../estatell/estatell-keyport` | Go agent that writes eLock key cards over USB | Only if Roommah units use card locks |
| `../estatell/elock-dock` | Standalone local eLock door-lock manager | Reference only |

## Glossary

Draft terms. Confirm with the user before they reach the database schema.

| Term | Meaning |
| --- | --- |
| Property | One building or site that a host or company manages |
| Unit | One bookable place: an apartment, house or room. Estatell calls this a room |
| Unit type | A group of similar units sold at one price. Estatell calls this a room type |
| Owner | The person who owns a unit and receives a share of its revenue |
| Host / operator | The company or person running the units |
| Stay | One guest booking of one unit for a date range |
| Folio | The bill for a stay: charges, taxes and payments |
| Turnover | Cleaning a unit between two stays |
| Channel | An OTA such as Airbnb or Booking.com, connected through a channel manager |
