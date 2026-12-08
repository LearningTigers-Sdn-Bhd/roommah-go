# Packages

**Scope:** Port (from [features.md](../features.md))
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs:
  - `docs/09-packages/01-inclusions.md`
  - `docs/09-packages/02-package-prices.md`
  - `docs/09-packages/03-package-activities.md`
  - `docs/09-packages/04-cross-property-packages.md`
  - `docs/09-packages/05-day-packages.md`
  - `docs/08-rates/03-pricing-strategies.md` (Package pricing strategy, Package nights and inclusions, Single supplement)
- Code (read for behaviour only):
  - `app/Actions/Rates/SaveRatePlanInclusions.php`, `SavePackagePricing.php`, `SaveRatePlanActivities.php`, `SaveRatePlanPackageLegs.php`
  - `app/Actions/Packages/CreatePackageBooking.php`, `CancelLinkedPackageStay.php`
  - `app/Actions/NightAudit/PostRoomCharges.php`, `FixPackageNightPrice.php`
  - `app/Services/Packages/InclusionAllocator.php`, `PackagePriceOverlap.php`, `PackagePriceQuote.php`, `PackageStayDates.php`, `PackagePartyPrice.php`, `ReservationPackage.php`, `ReservationPackageTags.php`
  - `app/Services/Rates/Pricing/PackagePricing.php`
- Tests (the expected results):
  - `tests/Feature/Packages/InclusionAllocatorTest.php`
  - `tests/Feature/Rates/RatePlanInclusionTest.php`
  - `tests/Feature/Packages/PackagePriceTest.php`
  - `tests/Feature/Packages/PackagePricingTest.php`
  - `tests/Feature/Packages/PackagePricingEdgeCasesTest.php`
  - `tests/Feature/Packages/DerivedPackageTest.php`
  - `tests/Feature/Packages/FixPackageNightPriceTest.php`
  - `tests/Feature/Packages/PackageItineraryTest.php`
  - `tests/Feature/Packages/CreatePackageBookingTest.php`
  - `tests/Feature/Packages/CancelLinkedPackageStayTest.php`
  - `tests/Feature/Packages/PackagePartyChangeTest.php`
  - `tests/Feature/Packages/DayPackageTest.php`
  - `tests/Feature/Rates/RatePlanActivityTest.php`

## What changes for short-term rentals

- Uses Roommah's `unit` / `unit_type` terminology (`package_unit = 'per_unit'` instead of `'per_room'`, `package_prices.unit_type_id` instead of `room_type_id`) and Roommah's `stays` + `stay_nights` model (one stay per unit, grouped via `stay_groups` for multi-unit stays).
- **Day packages reuse day use:** Roommah does not yet have a Facilities/Events module. A day package (`pricing_basis = 'package'`, `fixed_nights = 0`, `package_prices.unit_type_id IS NULL`) reuses Roommah's existing day-use booking path (`stay_type = 'day_use'`, `actions/ledger/day_use_*.go`) instead of forking a separate booking flow. Pricing uses the full package pricing engine (pax tiers, child amounts, free infants, single supplement, derived percent) and day-use check-in posts the block (splitting inclusions onto their charge items when present).
- **Package activities without Facilities:** Because Roommah does not yet have a `facilities` table, `rate_plan_activities` references a property's existing `charge_items` (`charge_item_id`, `name`, optional `starts_at`/`ends_at`, `day_offset` 0..60, `is_default_selected`, `position`) and booked in-package activities save into `stay_package_activities` (`included_in_package = true`, never double-charged). When Facilities ships later, a nullable `facility_id` can attach cleanly without breaking existing records.
- **Dorm beds:** The package migration extends the pricing basis check from `2026_12_08_000150_add_dorm_beds_and_pricing.go`. Cross-property dorm lines expand into one stay per occupied bed. A child priced Free on the package can share an adult's bed on the same line.

## Decisions made

1. **Action layer placement:** Inclusion CRUD/allocation, package pricing/quoting, package activities settings, and cross-property itinerary settings live in `actions/inventory` (Layer 1). Cross-property permission checks (`core.ActiveUserPropertyIDs`, `core.UserHasPropertyPermission`) live in `actions/core` (Layer 0) so both `actions/inventory` and `actions/ledger` stay acyclic. Ledger posting, day-package day-use booking, stay date/party changes, fix-price recovery, stay package activities, and cross-property package bookings live in `actions/ledger` (Layer 2). Timeline edits in `actions/operations` (Layer 3) call `ledger.PlanPackageStayDates`.
2. **Inclusion folio lines use `source_type = 'stay_night_inclusion'`:** Posting a night with inclusions writes the unit-revenue remainder on `source_type = 'stay_night'` (`idempotency_key = 'night:{id}'`) and each non-zero inclusion on `source_type = 'stay_night_inclusion'` (`source_id = night.ID`, `charge_item_id = item.ID`, `idempotency_key = 'night:{id}:inc:{inclusion_id}'`). Existing room revenue, ADR, RevPAR, owner statement, and accounting queries stay exact automatically, and each inclusion routes and posts under its own charge item's transaction code and taxes.
3. **Meals integration:** Remove the temporary `services.Services.MealInclusions` hook and query `rate_plan_inclusions` directly in `actions/reports/meal_counts.go` via `inventory.PropertyMealInclusions`. The meal count input carries the stay's day-use flag so day-use stays are excluded from meal counts.
4. **Cross-property bookings in Roommah's stay model:** Each selling-property unit is booked through `CreateStay` (grouped in a `stay_group` when more than one unit is booked); each partner-property leg books its own stays at `0.00` on the partner's active complimentary plan with its own copied guest record and remarks. `package_stays` links every stay in the package under one `package_group_id` UUID, and `package_external_legs` records third-party hotels.
5. **Reusing day-use for day packages:** A day package (`pricing_basis = 'package'`, `fixed_nights = 0`) is priced with `inventory.QuoteDayPackage` (reading `package_prices` where `unit_type_id IS NULL`) inside `actions/ledger/day_use_booking.go`, and uses `CreateStay` with `StayType = StayDayUse`. Day packages are available to staff and are excluded from overnight quotes and online booking.

6. **Channel distribution:** Package rates are excluded from Channex sync. They use a total set by arrival date and party size, while this integration sends prices by calendar night.
7. **Linked-stay visibility:** Staff see linked stays where they have reservation view permission. Cancelling a linked stay requires reservation management at the target property.
8. **Activity history:** Removing a suggestion turns it off. Booked activities retain their original suggestion and details.
9. **Price overrides:** Staff need rate override permission and enter a reason to replace a package total. The server applies the new total and checks that it covers inclusions.

## Behaviour

### Inclusions
- Staff with `rates.manage` configure inclusions on any active rate plan (nightly or package) at `/p/{code}/rates/plans/{plan}/inclusions`.
- Saving replaces the full ordered list in one transaction (`position = 0..n-1`): rows with `id` update, rows without `id` insert, omitted rows delete. No-op saves are not logged; changes log `rate_plan.inclusions_updated`.
- Picking a charge item prefills its charging unit and default amount; picking a meal period prefills `starts_on`/`ends_on` from `models.DefaultMealPeriodFromName` (or `arrival_day` → `departure_day` for custom names).
- Inclusions with `meal_period_id` feed `core.ResolveMealEntitlements` and the Meal counts report.

### Package prices & pricing strategy
- Staff create Package rate plans (`pricing_basis = 'package'`, `fixed_nights` 0..30, `package_unit` `per_guest` or `per_unit`, optional `extra_night_rate_plan_id` for overnight packages, optional `drop_out_pricing` `keep_price` or `reprice`).
- Staff manage arrival periods, pax tiers (`min_pax`..`max_pax`), per-row child amounts, and allowed arrival weekdays at `/p/{code}/rates/plans/{plan}/package-pricing`.
- Derived packages follow a parent package with the same `fixed_nights` and `package_unit` by `percent` only, clear their own `package_prices`, lock `fixed_nights` on both parent and child, and keep their own arrival weekdays and inclusions.
- Overnight quotes require `nights == fixed_nights`, match the arrival period and paying-guest pax tier, apply single supplement (once per stay for 1 adult on `per_guest`, waived if sharing with a child older than the infant band), apply derived percent, and re-spread nights with `SpreadByInclusions` so each night covers its inclusions.
- Nightly plans check `CheckNightlyInclusions` at quote and refuse `rate_below_inclusions` if any night's pre-discount price cannot cover its inclusions.
- Booking-time `override_total` on a package spreads via `SpreadByInclusions`.
- Night audit `exceeds_night_amount` exceptions on package stays can be previewed and resolved with `FixPackageNightPrice` (re-spreading uncharged nights or the whole stay with `reservations.change-price` permission).

### Package stay changes after booking
- **Dates (Move / Shorten / Extend):** Confirmed stays move package nights in order; shortening spreads the full package total proportionally across remaining nights; checked-in early departure charges unused package nights as the fee (waivable with reason); nights beyond the package quote on `extra_night_rate_plan_id` (or refuse `package_extra_plan_missing`).
- **Party changes:** Re-quotes the whole booking on the package plan from the package's first day. Higher totals always charge; lower totals apply only when `drop_out_pricing = reprice` (default keeps booked price). The difference spreads proportionally over uncharged package nights (refused with `package_nights_charged` if all package nights are posted). Extra nights re-quote on the extra nights plan.

### Package activities
- Staff with `rates.manage` configure suggested activities on package plans at `/p/{code}/rates/plans/{plan}/activities` (`charge_item_id`, `name`, optional `starts_at`/`ends_at`, `day_offset` 0..60, `is_default_selected`).
- On overnight booking, ticked package activities save into `stay_package_activities` with `included_in_package = true` (included in the package price). Past and day-use stays take no activities.

### Cross-property packages
- Staff with `rates.manage` configure an itinerary on a package plan at `/p/{code}/rates/plans/{plan}/itinerary`: own property (exactly once for overnight packages), group partner properties the actor has access to (with an active complimentary plan of that property, each partner at most once), and third-party hotels by name. Day packages allow third-party legs only.
- Staff with `reservations.manage` at the selling property and every partner property in the itinerary book a cross-property package at `/p/{code}/stays/package` (`POST /p/{code}/stays/package/quote` and `POST /p/{code}/stays/package`).
- The selling stay(s) hold 100% of the fixed package price (quoted from the itinerary's first day for `fixed_nights` across the whole party); partner stays book at `0.00` on their complimentary plan with copied booker guest and remarks. Any refusal rolls back every property's stay.
- Stay detail pages show the **Package** itinerary card with overlap warnings and **Cancel** on confirmed partner stays (requires `reservations.manage` at that partner property and logs `package.linked_stay_cancelled`). Stays list shows a **Package** badge and summary line.

### Day packages
- Package plans with `fixed_nights = 0` and unit-agnostic `package_prices` (`unit_type_id IS NULL`).
- Quoted via `QuoteDayPackage` (and `POST /p/{code}/stays/day-package-quote`) with pax tiers, row/plan child amounts, free infants, and single supplement.
- Booked through Roommah's existing day-use booking path (`CreateStay` with `StayType = StayDayUse`), reusing day-use slot checks, unit availability, folio posting, walk-in, past day use, and night audit.

## Rules

- **Inclusions allocation (`AllocateInclusions`):**
  - `per_night`: `allocated_amount × quantity × 1` every night.
  - `per_guest_night`: `allocated_amount × quantity × guests` every night.
  - `per_stay`, `per_item`: `allocated_amount × quantity × 1` on first night only.
  - `per_guest`: `allocated_amount × quantity × guests` on first night only.
  - Zero-amount lines are omitted. Refused if `guests < 1` (`guests_required`) or sum exceeds night amount (`exceeds_night_amount`).
  - Example: RM 300.00 night with Breakfast RM 25.00 `per_guest_night` × 2 guests → Unit RM 250.00 + Breakfast RM 50.00.
- **Package pricing & inclusion fitting:**
  - RM 600.00 per adult × 2 adults + child at 50% (2 nights with zero inclusion allocation) = RM 1,500.00 → RM 750.00 + RM 750.00 (`base` 600.00, `extra` 150.00 per night).
  - RM 500.00 over 3 nights with zero inclusion allocation → `166.67`, `166.67`, `166.66` (floor-to-first).
  - Dive Package (RM 880.00/adult, 2 adults, 3 nights; meals RM 100/guest/night, diving RM 180 × 2/guest once) → total RM 1,760.00, nights `1066.67`, `346.67`, `346.66`; night 1 room remainder `146.67`.
  - TK09 pax tiers (4 nights): 2 pax `3589.00` (child `2871.00`), 3–5 pax `3539.00` (child `2831.00`), 6–8 pax `3487.00`; 2 adults = `7178.00`, 2 adults of 4-pax party = `7078.00`, 2 adults + child 8 (3 pax) = `9909.00`, 2 adults + free infant = `7178.00` (2 paying).
  - Single supplement (TK09 `3589.00` + `1455.00` supplement): 1 adult = `5044.00`; 1 adult + child 8 (`2871.00`) = `6460.00` (waived); 1 adult + infant 2 (`1795.00`) = `6839.00` (applied).
  - Derived package (-10% on RM 600.00 × 2 = RM 1,200.00): RM 1,080.00 → `540.00` + `540.00`; with RM 300.00/guest once → `840.00` + `240.00`.
  - TK07 day package (`398`/`344`/`290`, child `318`/`275`/`232`, infant free, single supplement `288`): 2 adults = `796.00`, 1 adult = `686.00`, 1 adult + child 6 = `716.00`, 2 adults + child 8 + infant 2 (3 paying) = `963.00`, 6 adults = `1740.00`.
- **Arrival weekdays:** Empty rows = any day; saving all 7 stores 0 rows. Checked in `CheckRestrictions`.
- **Property scoping:** Every query scopes by `property_id` (404 across properties). Cross-property package settings and bookings verify group membership and active user access/permissions (`reservations.manage`) at every partner property.

## Data

- `rate_plan_inclusions` (migration `2026_12_08_000160`): property-scoped, `ON DELETE RESTRICT` on `charge_item_id` and `meal_period_id`, `numeric(12,2)` money, CHECK constraints on enums, `quantity >= 1`, `allocated_amount >= 0`.
- `rate_plans` additions + `package_prices`, `package_price_child_amounts`, `rate_plan_arrival_weekdays` (migration `2026_12_08_000161`): additive `rate_plans_pricing_basis_check`, `numeric(12,2)` amounts, `min_pax`/`max_pax` 1..99 CHECKs.
- `rate_plan_activities`, `stay_package_activities`, `rate_plan_package_legs`, `package_stays`, `package_external_legs` (migration `2026_12_08_000162`): property-scoped, CHECK constraints on leg consistency, dates, and `included_in_package = true`.
- Ledger immutability: night inclusion lines post with unique idempotency keys (`night:{id}:inc:{inc_id}`, `dayuse:{stay_id}:inc:{inc_id}`) and are reversed on price corrections rather than mutated.

## Pages and routes

- `GET/PUT /p/{code}/rates/plans/{plan}/inclusions` → `Rates/Inclusions.tsx`
- `GET/PUT /p/{code}/rates/plans/{plan}/package-pricing` → `Rates/PackagePricing.tsx`
- `GET/PUT /p/{code}/rates/plans/{plan}/activities` → `Rates/Activities.tsx`
- `GET/PUT /p/{code}/rates/plans/{plan}/itinerary` → `Rates/Itinerary.tsx`
- `GET /p/{code}/stays/package`, `POST /p/{code}/stays/package/quote`, `POST /p/{code}/stays/package` → `Stays/CreatePackage.tsx`
- `POST /p/{code}/stays/{stay}/package/cancel-linked`
- `POST /p/{code}/stays/day-package-quote`
- `POST /p/{code}/night-audit/exceptions/{exception}/fix-price/preview` & `/fix-price`
- Updated: `Rates/Plans.tsx` (create/edit package plans + links to Inclusions, Package pricing, Activities, Itinerary), `Stays/Index.tsx` (Package badge & summary line + New package booking link), `Stays/Show.tsx` (Package itinerary card & booked in-package activities).

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestInclusionAllocatorRules` | `InclusionAllocatorTest.php` | RM 300/250/50 split, all 5 charging units, exact sum, zero omitted, exceeds/guests refused |
| `TestRatePlanInclusionsCRUDAndValidation` | `RatePlanInclusionTest.php` | Ordered save, no-op unlogged, foreign ID/property refused, permissions & scoping |
| `TestMealCountsReportRowsTotalsAndStatuses`, `TestMealCountsReportExcludesDayUseStaysFromDatabase` | `MealCountsReportTest.php` | Direct DB meal inclusions on plan show up in report; day-use stay excluded |
| `TestPackagePricingQuotesAndDivePackageSplit` | `PackagePricingTest.php` | RM 1,500 split (750+750), Dive Package 1066.67/346.67/346.66 inclusion fitting |
| `TestPackageSingleSupplementPaxTiersAndWeekdays` | `PackagePriceTest.php`, `PackagePricingTest.php` | Single supplement, pax tiers & free infant tier rule, arrival weekday gate, overlap check |
| `TestDerivedPackageAndNightsLock` | `DerivedPackageTest.php` | Percent-only derivation, derived quote 540+540, fixed_nights locked while followers exist |
| `TestDayPackageTK07Quote` | `DayPackageTest.php` | TK07 day package pax tier quotes and out-of-range refusal |
| `TestNightChargesPostInclusionsAndCorrect` | `PostRoomChargesTest.php` | Night posting splits unit & inclusion lines with separate codes/stats; ChangeNightPrice reverses & re-posts |
| `TestFixPackageNightPriceUnchargedRespread` | `FixPackageNightPriceTest.php` | Fix price uncharged respread (946.67/586.67/226.66), night 1 posts room 26.67, resolves exception, logs respread |
| `TestPackageTimelineDatesAndPartyChange` | `PackagePartyChangeTest.php`, `PackageChangeRulesTest.php` | Extend on extra night plan or refuse missing plan; added guest pays, drop-out keep_price |
| `TestDayPackageDayUsePathAndPackageActivities` | `DayPackageTest.php`, `RatePlanActivityTest.php` | Day package booked via day-use path & splits inclusions on check-in; overnight package saves in-package activities |
| `TestPackageActivitiesCRUDAndValidation` | `RatePlanActivityTest.php` | Ordered activities CRUD, no-op unlogged, non-package 404, time validation, permissions |
| `TestPackageItineraryCRUDAndValidation` | `PackageItineraryTest.php` | Group lodge scoping, seller+partner+external legs, day package third-party-only |
| `TestCrossPropertyPackageBookingRollbackAndCancelLinked` | `CreatePackageBookingTest.php`, `CancelLinkedPackageStayTest.php` | Atomic seller+partner+external booking, partner permission rollback, override reason, package card & tag, cancel linked stay |

## Follow-up

- Session capacity, activity run sheets, and booking a tour onto an existing stay require the Facilities module.
- Channex needs an arrival-based package price contract before it can sell package rates.
