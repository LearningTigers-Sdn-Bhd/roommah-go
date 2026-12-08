# Dorm beds and bed bookings

**Scope:** Port (from [features.md](../features.md): Beds (dorms), bed room types; Bed bookings; Dorm beds housekeeping; Dorm strategies channels; Per-bed pricing strategy)
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs:
  - `docs/05-rooms/03-beds.md`
  - `docs/08-rates/03-pricing-strategies.md` (Per-bed pricing)
  - `docs/10-availability/01-availability-service.md` (Bed availability and blocks)
  - `docs/12-reservations/03-bed-bookings.md` (Bed bookings, child beds, whole dorm)
  - `docs/18-front-desk/02-room-and-bed-assignment.md` (Bed assignment and auto-assign)
  - `docs/19-housekeeping/04-dorm-beds.md` (Dorm bed housekeeping)
  - `docs/21-channels/03-dorm-strategies.md` (Channex dorm strategies)
- Code (read for behaviour only):
  - `app/Features/BedRoomTypes.php`
  - `app/Actions/Rooms/{CreateBed,UpdateBed,ArchiveBed,RestoreBed,GenerateBeds}.php`
  - `app/Services/Rooms/{BedLabelGenerator,BedRoomLetters}.php`
  - `app/Services/Rates/Pricing/PerBedPricing.php`
  - `app/Actions/Reservations/AssignBed.php`
  - `app/Actions/Housekeeping/{CreateBedStatus,UpdateBedStatus,SyncDormRoomStatus}.php`
  - `app/Services/Channels/Dorm/{DormChannelStrategy,BedAsUnitStrategy,NativeDormStrategy,DormStrategyResolver}.php`
- Tests (the expected results):
  - `tests/Feature/Rooms/BedTest.php`
  - `tests/Feature/Rooms/GenerateBedsTest.php`
  - `tests/Feature/Reservations/WholeDormBookingTest.php`
  - `tests/Feature/Housekeeping/DormBedsTest.php`
  - `tests/Feature/Channels/DormChannelTest.php`

## What changes for short-term rentals

- Roommah uses **unit** and **unit type** instead of room and room type (`sell_unit`: `unit` | `bed`, `whole_unit_id`, `units/{unit}/beds`).
- Roommah tracks housekeeping status on `units.housekeeping_status` (no separate `room_statuses` table), so each bed stores `housekeeping_status`, `status_changed_by`, and `status_changed_at` directly on `beds` rather than adding a second `bed_statuses` table. Property ownership stays normalized on `units` (no `property_id` on `beds`).
- Permissions reuse Roommah's existing permission names (`units.view`, `units.manage`, `cleaning.view`, `cleaning.update`, `cleaning.inspect`, `reservations.manage`, `channels.manage`).
- Feature flag is `bed-room-types` (`features.BedRoomTypes`), default off per property, gated with `guards.RequireFeature{Flag: features.BedRoomTypes}`.

## Decisions made

- Day use is limited to whole-unit selling. A unit type's selling mode is fixed at creation. A unit may move to another type once no current or upcoming day-use bookings remain and any day-use checkout date has passed. Availability also checks concrete units across both kinds of bookings.
- **No overlap between whole-unit and bed bookings:** `IsUnitFreeExcludingStay` and `FreeUnits*` exclude units with any active bed stay (`stay_nights.bed_id` in that unit) or bed block; `IsBedFreeExcludingStay` and `FreeBeds*` exclude beds whose dorm unit has any active whole-unit stay (`stay_nights.unit_id = dorm.id`), whole-unit block (`unit_blocks.bed_id is null`), or booking hold. Whole-dorm buyouts check every active bed of the dorm unit.
- **Bed housekeeping columns on `beds`:** Mirrors `units.housekeeping_status`, avoids extra joins, keeps the cleaning board query count constant regardless of bed count, and keeps property scoping normalized on `units`.
- **Whole-dorm buyout shape:** Matches Estatell — creates one stay per active bed inside a `StayGroup`, each with `whole_unit_id = dorm.ID` and assigned to its bed (`bed_id`), splitting any `override_total` with floor-to-first cents allocation (e.g. RM 200.00 across 3 beds = 66.67, 66.67, 66.66).
- **Channex multi-bed dorm ingestion:** When an OTA booking maps to a `bed` unit type, each room entry expands into `max(1, adults + children)` bed stays (infants do not consume a bed), splitting room and per-night amounts floor-to-first across beds, with `adults = 1, children = 0` per bed stay and individual guest names mapped in order. Multiple bed stays from one OTA booking are grouped in a `StayGroup` and linked back to the revision. Private-unit multi-room OTA bookings retain Roommah's existing single-unit guard.

## Behaviour

1. **Feature gate (`bed-room-types`):** Platform admins turn `bed-room-types` on per property via the existing property features page. While off, all bed management routes answer `404` and creating a `bed` unit type is refused.
2. **Unit types with `sell_unit`:** Staff with `units.manage` can create a unit type with `sell_unit = "bed"` when `bed-room-types` is active. A unit that already has beds (active or archived) cannot change to a `unit`-sold unit type, though it may move to another `bed` unit type. A unit without beds can change unit type freely.
3. **Beds CRUD and generator:**
   - Staff with `units.manage` add (`POST /p/{code}/units/{unit}/beds`), rename (`PUT /p/{code}/units/{unit}/beds/{bed}`), archive (`POST .../archives`), restore (`DELETE .../archives`), and bulk-generate (`POST /p/{code}/beds/generate`) beds.
   - Labels are trimmed, required, max 30 chars, case-insensitively unique among active beds in the same unit. Archiving frees the label; two units may share a label.
   - `GenerateBeds` takes `count` (1–50), optional `prefix` (max 10), and optional `unit_ids`. Without `unit_ids`, it fills every active dorm unit that has no active beds. Each active dorm unit receives a deterministic Excel-style letter (`A`..`Z`, `AA`, `AB`, ...) by its position among active dorm units; numbering continues after the highest active `<prefix><digits>` label (ignoring renamed labels and archived beds).
   - New beds start with their dorm unit's current `housekeeping_status`.
   - Archiving a unit leaves its beds as they are. Restoring a bed fails if its unit is archived or an active bed in the unit already uses its label.
4. **Per-bed pricing (`per_bed`):**
   - Rate plans accept `pricing_basis = "per_bed"`.
   - `QuoteStay` / `QuoteBeds` charges `bed_rate * beds` per night (`extra = 0`, `supplement = 0`).
   - Long-stay fixed-amount discounts scale by bed count (1 per single-bed stay, `beds` when quoting multiple beds).
   - Derived plans following a `per_bed` parent adjust per bed and work for whole-dorm discounts (e.g. `-10%`).
   - A `bed` unit type accepts a child's own bed (`adults = 0, children = 1`) at the bed rate.
5. **Availability and blocks:**
   - `CountActiveUnitsByType` and `UnitTypeAvailability` count active beds of active units for `sell_unit = "bed"` unit types.
   - Open `unit_blocks` with `bed_id IS NULL` block the whole unit (every active bed of a dorm unit). Open `unit_blocks` with `bed_id IS NOT NULL` block only that active bed. Duplicate blocks on the same bed/night count once.
   - Whole-unit stays and bed stays in the same unit never overlap.
6. **Bed bookings, whole-dorm buyouts, and assignment:**
   - Single-bed stays (`POST /p/{code}/stays`) and multi-bed / group bookings (`POST /p/{code}/stay-groups`) support `bed_id`, `beds` (N beds = N stays in one group, optional `bed_ids`), and `whole_unit_id` (whole-dorm buyout).
   - Whole-dorm buyouts verify the unit is an active dorm of the line's unit type and every active bed is free on every night. `override_total` is split floor-to-first across the beds (RM 200.00 / 3 = 66.67, 66.67, 66.66).
   - `GET /p/{code}/availability/free-units` returns free beds and `whole_units` (dorms whose every active bed is free for the dates).
   - `ChangeStayGuests` enforces at most 1 guest per bed stay (`ErrBedUnitFull`).
   - Bed assignment (`GET/POST /p/{code}/stays/{stay}/unit-assignment` and auto-assign) supports per-night bed assignment and moves from a given night onward, auto-assigning by door-lock unit first, Clean/Inspected bed before Dirty, unit group position, unit position, bed position.
7. **Dorm bed housekeeping:**
   - `PUT /p/{code}/cleaning/units/{unit}/beds/{bed}/status` updates a single bed's status (`Dirty -> Clean -> Inspected`, any -> `Dirty`; `Inspected` requires `cleaning.inspect`; blocked bed or dorm unit is refused).
   - `SyncDormUnitStatus` recalculates the dorm unit's `housekeeping_status`: `Dirty` if any active bed is dirty, `Inspected` if all active beds are inspected, else `Clean`.
   - Updating the whole dorm's status updates every active bed (leaving archived beds untouched).
   - Checking out a bed stay marks only that bed `Dirty` and syncs the dorm unit status.
   - Night audit marks only stay-over checked-in guests' beds `Dirty` and leaves empty beds untouched.
   - The cleaning board includes dorm counts (`"2 of 3 beds tonight"`, movement badges, earliest arrival, latest departure), per-bed status/moves/guest remarks, and runs in constant queries regardless of bed count.
8. **Channex dorm strategies:**
   - `DormStrategy` enum: `bed_as_unit` (default) and `native_dorm` (pending staging verification; platform/property/mapping defaults resolve to `bed_as_unit` until verified).
   - `BedAsUnit` syncs a dorm unit type as `room_kind = "room"`, `count_of_rooms = active beds`, `occ_adults = 1`, `occ_children = 0`, `default_occupancy = 1`, with `sell_mode = "per_room"`, occupancy 1.
   - Capability checks refuse non-`per_bed` plans on dorm types, refuse `per_bed` plans on private unit types, and refuse dorm types with 0 active beds.
   - ARI sends bed price at occupancy 1 and free bed availability.
   - OTA ingestion expands a dorm room entry with `adults + children` guests (excluding infants) into one bed stay per guest, splitting total and nightly prices floor-to-first.

## Rules

- **Bed label uniqueness:** `unique (unit_id, lower(label)) where archived_at is null`; `label` trimmed and non-empty (`1..30` chars).
- **Generator count:** `1..50`; prefix `0..10`; letters `0 -> A`, `25 -> Z`, `26 -> AA`, `27 -> AB`, `51 -> AZ`, `52 -> BA`.
- **Whole-dorm split:** RM 200.00 across 3 beds -> `66.67`, `66.67`, `66.66`. Without override, 3 beds x 2 nights x RM 40.00 = `240.00`.
- **OTA dorm split:** RM 100.00 (2 nights x RM 50.00) for 2 adults + 1 child + 1 infant -> 3 bed stays (`33.34`, `33.33`, `33.33`; nights `16.67/16.67`, `16.67/16.67`, `16.66/16.66`) each with `adults = 1, children = 0`.
- **Money:** All amounts use `numeric.Decimal` rounded to 2 decimals.
- **Tenant isolation:** Every query scopes through `property_id` (for beds via `units.property_id`), returning `404` across properties or when a bed does not belong to the route's unit.

## Data

- Migration `2026_12_08_000150_add_dorm_beds_and_pricing`:
  - `unit_types.sell_unit` (`varchar(10) not null default 'unit'`, CHECK `in ('unit', 'bed')`)
  - `beds` (`id`, `unit_id`, `label`, `position`, `housekeeping_status`, `status_changed_by`, `status_changed_at`, `archived_at`, `created_at`, `updated_at`, partial unique index on `(unit_id, lower(label)) where archived_at is null`)
  - `unit_blocks.bed_id` (nullable FK `beds(id)`)
  - `rate_plans` accepts `per_bed` alongside `per_unit` and `per_guest` with null day-use settings, and retains the full day-use pricing rules.
- Migration `2026_12_08_000151_add_bed_stays_and_dorm_strategy`:
  - `stays.bed_id` (nullable FK `beds(id)`) and `stays.whole_unit_id` (nullable FK `units(id)`) are empty for day use. A stay requires at least one adult, with an exception for overnight bookings with zero adults and one child. Day-use dates and the overlap exclusion keep their existing constraints.
  - `stay_nights.bed_id` (nullable FK `beds(id)`)
  - `platform_settings.default_dorm_strategy` (`varchar(20) not null default 'bed_as_unit'`)
  - `channel_properties.dorm_strategy` (nullable `varchar(20)`)
  - `channel_unit_type_mappings.dorm_strategy` (nullable `varchar(20)`)

## Pages and routes

- `POST /p/{code}/units/{unit}/beds` (`units.beds.store`, `units.manage`, feature `bed-room-types`)
- `PUT /p/{code}/units/{unit}/beds/{bed}` (`units.beds.update`, `units.manage`, feature `bed-room-types`)
- `POST /p/{code}/units/{unit}/beds/{bed}/archives` (`units.beds.archives.store`, `units.manage`, feature `bed-room-types`)
- `DELETE /p/{code}/units/{unit}/beds/{bed}/archives` (`units.beds.archives.destroy`, `units.manage`, feature `bed-room-types`)
- `POST /p/{code}/beds/generate` (`beds.generate`, `units.manage`, feature `bed-room-types`)
- `GET /p/{code}/availability/free-units` (`availability.free-units`, `reservations.view`)
- `POST /p/{code}/stays/quote` (`stays.quote`, `reservations.view`)
- `PUT /p/{code}/cleaning/units/{unit}/beds/{bed}/status` (`cleaning.units.beds.status`, `cleaning.update`)
- Frontend updates: `Units/Types.tsx` (sell unit badge), `Units/Index.tsx` (dorm bed count and bed management sheet/panel), `Cleaning/Index.tsx` (dorm bed summary and per-bed status controls).

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/inventory/beds_test.go` | `Rooms/BedTest.php` | Feature gate 404, bed CRUD, label validation, archive/restore, unit type switch guard, permissions, cross-property 404 |
| `tests/feature/inventory/generate_beds_test.go` | `Rooms/GenerateBedsTest.php` | Room letters A..Z/AA/AB, bulk generate, picked unit keeps letter, continuing numbers, prefix, validation |
| `tests/feature/inventory/bed_availability_pricing_test.go` | `Rates/PerBedPricing`, `AvailabilityService` | Per-bed pricing, child bed, long-stay discounts, bed/unit availability & blocks, whole-unit vs bed non-overlap |
| `tests/feature/ledger/bed_bookings_test.go` | `Reservations/WholeDormBookingTest.php` | Multi-bed booking, whole-dorm buyout with RM 200 split (66.67/66.67/66.66) and per-bed RM 240, overlap refusal, free-units & quote, bed assignment/auto-assign, 1 guest per bed |
| `TestDayUseRejectsBedSoldType`, `TestUnitWithFutureDayUseCannotBecomeDorm`, `TestChildBedBookingPersistsZeroAdults` | Roommah integration | Day-use bookings and quotes exclude dorms, a unit with future day-use stays cannot become a dorm, and child beds retain zero adults |
| `tests/feature/cleaning/dorm_beds_test.go` | `Housekeeping/DormBedsTest.php` | Initial bed status, sync dorm status, whole dorm sets active beds, blocked bed/invalid move refusal, checkout & night audit dirty bed, board counts/remarks, constant query count |
| `tests/feature/channels/dorm_channels_test.go` | `Channels/DormChannelTest.php` | BedAsUnit mapping/options, capability refusals, ARI bed price & availability, OTA 3-guest + 1-infant split (33.34/33.33/33.33), native dorm stays off until verified |

## Open questions

None.
