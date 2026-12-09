# Booking scenarios seeder

**Scope:** Port (from [features.md](../features.md))
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/12-reservations/07-booking-scenarios-seeder.md`
- Code (read for behaviour only): `database/seeders/BookingScenariosSeeder.php`
- Tests (the expected results): `tests/Feature/Seeders/BookingScenariosSeederTest.php`

## What changes for short-term rentals

- Uses Roommah's `operations` default role in place of Estatell's `front_desk` role (Decision 23).
- Single bookings (`S1`–`S14`, `B1`) create standalone `stays`, while multi-unit and multi-bed bookings (`G1`–`G10`, `B2`–`B4`) create `stay_groups` with one `stay` per unit/bed. Each stay's `notes` begins with `[CODE]` (for example `[G4] Partly cancelled group.`) so staff can filter any scenario from the stays list.
- Registered in `database/seeders/seeders.go` under the explicit name `booking-scenarios` (never invoked by the default `database` seeder).

## Behaviour

Running the `booking-scenarios` seeder (`laravel db:seed --seeder=booking-scenarios` or `client.Seed("booking-scenarios")`):

1. Checks if a property named `Kinabalu Hostel & Suites` already exists. If so, returns immediately without modifying it or any other property.
2. Runs the entire seed inside a single database transaction so any refused action leaves nothing behind.
3. Provisions `Kinabalu Hostel & Suites` in Kota Kinabalu (`Asia/Kuala_Lumpur`, MYR), activates `features.BedRoomTypes`, creates Owner, Manager and Operations staff accounts via invitations, configures `auto_assign_units = true` and `missed_arrival_policy = mark_no_show`, and opens its first business date at `D0 = today - 7`.
4. Seeds taxes (`SST`, `TTX` linked to unit revenue), charge items (`BREAKFAST`, `LAUNDRY_BAG`), 21 units across 4 unit types (10 Standard Double, 8 Deluxe Twin, 2 Family Suite, 1 6-Bed Dorm with 6 generated beds), 4 rate plans (`Room Only`, `Bed & Breakfast` with Breakfast inclusion, `Dorm Bed`, and derived `Corporate` `-10%` restricted to Borneo Ventures Sdn Bhd), 61 days of daily rates with Fri/Sat weekend pricing and a 3-night minimum stay on D15 for Standard Double Room Only, and 64 Malaysian and international guests.
5. Books all 28 scenarios (`S1`–`S14`, `G1`–`G10`, `B1`–`B4`) on `D0` using production actions (`ledger.CreateStay`, `ledger.CreateStayGroup`, `ledger.ChangeStayGuests`).
6. Replays front-desk events for `D0`–`D6` (check-ins, cancellations, reinstatements, advance bank transfer on `G8` Master folio, settle & check-outs, early check-outs on `S10` and `B2[0]`, stay extension on `S9`, mid-stay unit move on `S8`, unit addition on `G9`, manual laundry charge routed to `G2` Master folio) and runs `ledger.RunNightAudit` at the end of each day so the property lands on `D7 = today` with 7 closed business dates.

## Rules

- Production actions only; no raw inserts or status overrides.
- Idempotent on re-run and strictly isolated from existing properties.
- Night audit posts room charges only for stays that slept (`S1`: 2 nights, `S9`: 4 nights, `G6`: 0, `S14`: 0).
- Price override remainder on `S4` splits RM 100.00 across 3 nights as `33.33`, `33.33`, `33.34`.

## Data

Uses existing tables only (`properties`, `property_settings`, `business_dates`, `unit_types`, `units`, `beds`, `rate_plans`, `daily_rates`, `companies`, `guests`, `stays`, `stay_groups`, `stay_nights`, `folios`, `folio_lines`, `payments`, `night_audits`).

## Pages and routes

None. Invoked via `laravel db:seed --seeder=booking-scenarios`.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestBookingScenariosSeederBuildsPropertyAndRollsForwardToToday` | `the booking scenarios seeder builds the property and rolls it forward to today` | Live property, 21 units, 6 beds, 4 rate plans, 60 stays across 28 scenarios, 7 closed dates and today open |
| `TestBookingScenariosSeederEveryScenarioReachesExpectedStatusAndAuditPostsOnlySleptNights` | `every scenario reaches its expected status` & `the night audit posts room charges only for stays that slept` | Every scenario status (`G6` `[cancelled, no_show]`, `B2` `[checked_out, checked_in, checked_in, no_show]`, `G9` 3 units) and posted nights (`S1`: 2, `S9`: 4, `G6`: 0, `S14`: 0) |
| `TestBookingScenariosSeederIsIdempotentAndLeavesOtherPropertiesUntouched` | `running the booking scenarios seeder twice does not add a second property` | Re-run skips cleanly and never touches other properties |

## Open questions

None.
