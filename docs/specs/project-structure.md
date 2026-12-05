# Project structure

Status: Done (2026-12-05). See "Result" at the end.

## Survey (2026-12-05)

| Folder | Today | Verdict |
| --- | --- | --- |
| `actions/` | 133 files in one Go package, about 26,000 lines | **Split by domain** (below). This is the main cleanup and the main speed gain |
| `handlers/` | 176 handler packages side by side in one flat folder | **Group into domain folders**, keeping one package per resource as the framework expects |
| `tests/feature/` | 67 test files in one package; one 92 MB test binary relinks on every change | **Split into one test package per domain**, with shared fixtures in `tests/fixtures` |
| `services/` | Curlec, Channex and TTLock clients next to the wiring file | **One package per integration** under `integrations/`; `services/services.go` only wires them, as the framework guide says |
| `middleware/` | App package named `middleware` clashes with the framework's package, so files import it as `appmiddleware` | **Rename to `guards`** so no alias is needed |
| `docs/specs/` | File names carry build phase numbers | **Rename by topic** and update links |
| `models/` | 64 small files, one package | Keep. Models reference each other, so splitting would create import cycles |
| `routes/` | 15 files, already one per domain | Keep |
| `database/` | Migrations, seeders and factories in the framework layout | Keep |
| `resources/js/` | Pages and components already grouped by domain | Keep |
| `commands/`, `jobs/`, `listeners/`, `events/`, `mails/` | 3 to 10 files each, framework layout | Keep |

## Actions: why split

`app/actions` is one Go package: 133 files, about 26,000 lines. Go always compiles a package whole, so editing any one file recompiles all 26,000 lines.

Measured on 2026-12-05 (Apple Silicon, warm build cache):

| Step after editing one file in `actions` | Time |
| --- | --- |
| Compile `actions` | 9.6 s |
| Compile dependents and link the feature test binary | about 3 s |
| Run one feature test (first run after a change) | about 2 s |
| Total edit-to-result | 13–15 s |

Compiler flags (`-gcflags=-c=8`, `-ldflags=-w`) made no difference. Feature tests already run in parallel (3 s for the whole package). Compiling this one package is now the slowest step in every edit-test loop, for people and AI agents.

Goal: an edit recompiles only its domain, usually 1,000 to 6,000 lines. Expected edit-to-result: 4–7 s. The plan is to measure again after the split.

## Target layout

Packages live under `app/actions/<domain>`. A package may import only packages in lower layers. The build fails on an import cycle, so this rule enforces itself.

| Layer | Package | Holds (current files) | Lines |
| --- | --- | --- | --- |
| 0 | `core` | activity log, property sequence, money split, feature flags, platform settings, property settings, staff notifications and mail log, small shared helpers (`trimOptional`, `derefString`, `randomHexToken`, `propertyToday`, `maxDate`, `monthStart`), signed guest link builders | ~1,100 |
| 1 | `access` | login, new device, trusted devices, two-factor, roles and grants, staff invitations and memberships, property groups, catalogues, charge items, payment methods, taxes, tax calculator | ~2,400 |
| 1 | `inventory` | units, unit types, blocks, daily rates, rate calendar, rate plans, rate quote, availability (including held-unit counts), channel ARI outbox recording (`RecordChannelARIChange`) | ~2,400 |
| 1 | `doorlocks` | door locks, passcodes, passcode sync | ~900 |
| 1 | `housekeeping` | cleaning task creation (`CreateTurnoverTaskFrom...`) | ~320 |
| 2 | `ledger` | stays, stay details, guests, guest documents, folios and folio files, payments, refunds, night charges, night price changes, Curlec orders and refunds, night audit, guest emails and templates, booking sources, registration terms | ~6,100 |
| 3 | `channels` | Channex connections, structure, ARI flush and full sync, webhook, ingestion, certification, notifications | ~2,300 |
| 3 | `booking` | booking engine: holds, basket, quote, payment, confirmation, cancellation, refunds, clients, content, registry, galleries, website | ~2,500 |
| 3 | `owners` | unit owners, ownerships, banks, logins, portal, costs, allocator, statements, payouts | ~4,500 |
| 3 | `guestapp` | registration cards, concierge, concierge view | ~740 |
| 3 | `operations` | dashboard, todo list, stay view, timeline edit, cleaning board | ~1,900 |
| 3 | `reports` | legal reports | ~720 |
| 4 | `onboarding` | onboarding steps, readiness, reminders, go-live, first owner, owner registration, property creation and default seeding | ~1,100 |
| 4 | `gateway` | Curlec webhook dispatch (routes a paid order to a folio payment or a booking hold) | ~150 |

## Dependencies that point the wrong way today, and the fix

Found by mapping which files reference which declarations (syntax-level, 133 files).

| Today | Fix |
| --- | --- |
| 23 files use `trimOptional` from `payments.go`; other small helpers sit in random files | Move them to `core` |
| `staff_notifications` uses `recordMailLog` from `guest_emails` | Mail log moves to `core` with staff notifications |
| `property_defaults` seeds roles, catalogues, booking sources, registration terms | `EnsurePropertySettings` stays in `core`; `SeedPropertyDefaults` moves to `ledger`, because channel ingestion seeds a new property before it posts OTA payments; property creation moves to `onboarding` |
| `availability` uses `loadHeldUnitCounts` from the booking engine | Held-unit counting moves to `inventory` |
| Rates and units call `RecordChannelARIChange` from channels | The ARI outbox insert moves to `inventory`; sending and syncing stay in `channels` |
| `rate_quote` uses stay date errors from `stays` | Errors and `lockUnitType` move to `inventory` |
| `curlec` webhook settles booking holds | Webhook dispatch moves to `gateway`; `postCurlecStayPayment` moves to `ledger` |
| Folio and night charges use `taxesForStay` from `booking_tax` | Moves to `ledger`; only the nationality filter stays in `booking` |
| Night audit and checkout create cleaning tasks | Task creation lives in `housekeeping`, below `ledger` |
| `guest_emails` reads door codes and builds concierge and pre-check-in links | `doorlocks` sits below `ledger`; link builders move to `core` |
| `channel_structure` uses `derefString` from `timeline_edit` | Moves to `core` |

About 40 lowercase helpers are used across these domains and become exported. To keep handlers on the safe entry points, a small architecture test fails if anything outside `app/actions/...` calls a function whose name ends in `Tx`.

## Handlers

Group the 176 packages into folders that match the action domains. Package names stay the same, so route files keep reading `bookingclients.Store`; only import paths change.

```
handlers/
  access/       accountpasswords, accountsecurity, roles, staff, invitations, sessions, ...
  admin/        adminproperties, adminfeatures, admingolive..., adminsettings, ...
  booking/      bookingapi, bookingclients, bookingsite, bookingmanage, ...
  channels/     channelconnections, channelmappings, channexwebhooks, ...
  cleaning/     cleaningtasks, cleaningtaskassignments, ...
  doorlocks/    doorlocks, doorpasscodes, doorlocksyncs, ...
  folio/        folios, foliocharges, foliovoids, payments, paymentrefunds, curlecorders, curlecwebhooks, ...
  guests/       guests, guestdocuments, guestprecheckin, guestconcierge, ...
  inventory/    units, unittypes, rateplans, ratecalendar, availability, ...
  onboarding/   onboarding, goliverequests, registrations
  operations/   dashboard, operations, calendar, nightaudits
  owners/       ownerstatements, ownerpayouts, ownerportal..., propertycosts, unitowners, ...
  reports/      policereports, nonnationalreports, ... exports
  settings/     propertysettings, catalogues, chargeitems, paymentmethods, notificationpreferences, ...
  stays/        stays, staystatuses, stayremarks, stayemails, ...
```

## Tests

`tests/feature` becomes one package per domain, such as `tests/feature/booking` and `tests/feature/ledger`. Shared helpers (`setupProperty`, `newDirectBooking` and similar) move to `tests/fixtures`. Each package gets its own small test binary and its own database copy. Editing one test relinks only that binary, and `go test -p 4` runs the packages side by side.

## Integrations and guards

- `services/curlec.go`, `services/channex*.go` and `services/ttlock.go` move to `integrations/curlec`, `integrations/channex` and `integrations/ttlock`. `services/services.go` keeps only the wiring.
- `middleware/` becomes `guards/`.

## Spec file names

| Today | New |
| --- | --- |
| `phase-0-spike.md` | `core-ledger.md` |
| `phase-1-foundation.md` | `foundation.md` |
| `phase-2-inventory-bookings.md` | `inventory-and-bookings.md` |
| `phase-3a-operations.md` | `operations.md` |
| `phase-3b-channels-locks-concierge.md` | `channels-locks-concierge.md` |
| `phase-3c-owners-reports.md` | `owners-and-reports.md` |
| `phase-4a-onboarding.md` | `onboarding.md` |
| `phase-4b-booking-engine.md` | `booking-engine.md` |

## How the move is done

1. A throwaway script using only Go's standard library (`go/ast`) moves one domain at a time:
   - changes the package clause;
   - qualifies references to other domains (`LogActivity(` becomes `core.LogActivity(`) and adds imports;
   - exports cross-domain helpers;
   - rewrites callers in `handlers/`, `commands/`, `jobs/`, `listeners/`, `routes/` and `tests/`.

   No new dependencies.
2. Order: spec renames, then `integrations/` and `guards/`, then actions domains (`core`, layer 1, `ledger`, layer 3, layer 4; the old `actions` package shrinks each step and is deleted at the end), then handlers folders, then test packages.
3. One commit per step (per domain for actions). Every commit passes: `gofmt -l .`, `go vet ./...`, `go run ./scripts/sizecheck`, `REDIS_TESTS=1 go test -p 4 -count=1 ./...`, `npm run types:check`, `npm run check`, `npm run build`.
4. No behaviour changes: no logic edits, no renamed routes, no schema changes. Any bug found during the move goes into a separate commit.
5. After the moves: update `AGENTS.md` and `README.md` (project layout, the layer rule, where new files go), measure edit-to-result again, and report before and after.

## Risks

- **Conflicts with feature builds.** Every builder edits `actions`. Run this only when no builder is active. Start the next build waves from the split layout.
- **Size.** About 26,000 lines of actions, 176 handler folders and 67 test files move, and about 200 files change imports. The script does the mechanical part; compile errors show anything it missed.
- **Wider exported surface.** About 40 helpers become exported. The `Tx` architecture test and the layer rule limit misuse.
- **Builder prompts.** Prompts that say `actions/<file>.go` must name the domain package instead.

## Result (2026-12-05)

Done as planned, with three placement changes found during the move:

- `SeedPropertyDefaults` sits in `ledger`, not `onboarding`, because channel ingestion seeds a new property before it posts OTA payments.
- `DedupePositiveIDs` moved to `core`; owners and reports both use it.
- The ARI outbox insert (`RecordChannelARIChange`) sits in `inventory`; holds and rates both record ARI changes.

Final layering, checked with `go list`: every package imports only lower layers, with no edges inside a layer. `tests/architecture` fails the build if code outside `actions/` calls a `Tx` function. All 184 tests kept.

Edit-to-result, same machine and method as the survey (warm cache, change one action file, run one feature test). "Before" ran on commit `f2dce1b` in a separate worktree:

| Edit | Before | After |
| --- | --- | --- |
| Body-only edit in a booking action | 15–16 s | 3.9–4.3 s |
| Body-only edit in a ledger action | 15–16 s | 5.2–5.7 s |
| Exported API change in booking | 37–40 s | 8.8–9.5 s |
| Exported API change in ledger (most dependents) | 37–40 s | about 20 s |

An exported change in `ledger` still rebuilds every package above it. If that becomes the common loop, split `ledger` further (stays and guests, folios and payments, night audit).
