# Meals

**Scope:** Port (from [features.md](../features.md))
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/07-meals/01-meal-periods.md`, `docs/07-meals/02-meal-entitlements.md`, `docs/22-reports/01-core-reports.md` (Meal counts section)
- Code (read for behaviour only):
  - `app/Actions/Meals/SaveMealPeriods.php`, `app/Actions/Meals/SeedMealPeriods.php`
  - `app/Enums/DefaultMealPeriod.php`, `app/Enums/InclusionStart.php`, `app/Enums/InclusionEnd.php`
  - `app/Services/Meals/MealPeriodOverlap.php`, `app/Services/Meals/MealEntitlementResolver.php`, `app/Services/Meals/MealTimeRule.php`, `app/Services/Meals/MealCounts.php`, `app/Services/Meals/MealCount.php`, `app/Services/Meals/MealPlanLabel.php`
  - `app/Services/Reports/MealCountsReport.php`
  - `app/Http/Controllers/Meals/MealPeriodController.php`, `app/Http/Requests/Meals/SaveMealPeriodsRequest.php`, `app/Http/Controllers/Reports/MealCountsReportController.php`
  - `resources/js/components/pms/settings/meal-periods-form.tsx`, `resources/js/pages/reports/meal-counts.tsx`
- Tests (the expected results):
  - `tests/Feature/Meals/MealPeriodTest.php`
  - `tests/Feature/Meals/MealEntitlementResolverTest.php`
  - `tests/Feature/Reports/MealCountsReportTest.php`

## What changes for short-term rentals

- Uses Roommah's `stays` table (one unit per stay) and the shared property reports screen and export pipeline (`Reports/Show.tsx` + `reportdownloads`).
- Out of scope here: POS meal check-in (later phase) and packages/rate plan inclusions (handled by a later packages task). The entitlement resolver, inclusion window enums (`InclusionStart`, `InclusionEnd`), `models.MealInclusion`, `core.MealPlanLabel`, and `services.Services.MealInclusions` hook are built so the packages task plugs straight in without changing meal code.
- Boat arrival/departure time trimming is supported in `core.ResolveMealEntitlements` and `core.AggregateMealCounts` behind the `trimByTimes` flag, ready for the transportation/boats module.

## Decisions made

1. **Time-of-day storage:** Store `meal_periods.starts_at` and `ends_at` as `varchar(5)` (`HH:MM`) with Postgres regex and `ends_at > starts_at` check constraints. This matches Roommah's existing `property_settings.check_in_time` and `check_out_time` columns, keeps lexicographic ordering identical in SQL and Go, and avoids `time` scan formatting mismatches. `MealCountsOnArrival` and `MealCountsOnDeparture` accept both `HH:MM` and `HH:MM:SS` strings by comparing the first 5 characters.
2. **Action layer placement:** Place meal period CRUD, overlap checks, stateless entitlement resolution, meal plan label formatting, and meal count aggregation in `actions/core` (Layer 0), matching `property_age_groups.go`. Both `actions/ledger` (property default seeding and future night audit messages), `actions/inventory` (future packages/inclusions), and `actions/reports` (meal counts report) can import them without layer cycles.
3. **Meal inclusion lookup before packages exist:** Expose an optional `MealInclusions func(ctx context.Context, propertyID int64) (map[int64][]models.MealInclusion, error)` hook on `services.Services`. When nil, properties have no meal inclusions yet and the Meal counts report shows its "No rate plan includes meals" empty state. Feature tests inject test inclusions via `services.From(client.Context()).MealInclusions` to exercise the full HTTP report and CSV/PDF export pipeline, and the packages task will wire the real `rate_plan_inclusions` query.
4. **Report catalog integration:** Register `meal-counts` in `reports.Catalog()` under the `Kitchen` category with a 31-day maximum range, server-generated quick date presets (`Today`, `Tomorrow`, `Next 7 days`, `This week`, `Next week`), optional `row_keys` filtering on CSV/PDF export, and custom `Section.EmptyMessage` support so the empty state distinguishes "No rate plan includes meals" from "No meals in these dates".

## Behaviour

### Meal periods
- Staff with `settings.manage` open `/p/{code}/settings/meal-periods` (linked from Property settings).
- Every Malaysian property receives Breakfast (`07:00`–`10:00`), Lunch (`12:00`–`14:30`) and Dinner (`19:00`–`22:00`) via `core.SeedMealPeriods` (also run during `ledger.SeedPropertyDefaults` and backfilled for existing Malaysian properties in the migration). Re-seeding does nothing once a property already has any meal period.
- Staff edit the full list in one table (Served, Name, Starts at, Ends at) and save with `PUT /p/{code}/settings/meal-periods`.
- Staff can add periods (up to 12 total), edit names and times, swap names between rows in one save, and toggle periods on or off. Only unsaved rows can be removed from the form; saved periods are never deleted.
- Periods are always returned ordered by `starts_at, id`.

### Meal entitlements
- `core.ResolveMealEntitlements(arrival, departure, guests, inclusions, arrivalTime, departureTime)` is stateless and stores no rows.
- Given a stay's arrival date, departure date, guest count and `[]models.MealInclusion`, it returns deduplicated `[]core.MealEntitlement` rows sorted by date, then meal `starts_at`, then `meal_period_id`.
- `models.DefaultMealPeriod` provides the default inclusion prefill windows for the future packages form: Breakfast (`day_after_arrival` → `departure_day`), Lunch (`arrival_day` → `departure_day`), Dinner (`arrival_day` → `night_before_departure`).

### Meal counts report
- Staff with `reports.view` open `/p/{code}/reports/meal-counts` (under `Kitchen` on `/p/{code}/reports`).
- Shows one row per date and meal period with guests (`Date`, `Meal`, `Adults`, `Children`, `Total`), sorted by date then meal `starts_at`, with a totals row summing `Adults`, `Children`, and `Total`.
- Includes quick-date presets (`Today`, `Tomorrow`, `Next 7 days`, `This week`, `Next week`), print view, and CSV/PDF export via `POST /p/{code}/reports/meal-counts/export` (supporting optional `row_keys` selection).

## Rules

- **Meal periods:**
  - At most 12 periods per property.
  - Names are trimmed, required, max 100 characters, and unique per property ignoring case.
  - `starts_at` and `ends_at` are valid `HH:MM` (24-hour) and `ends_at > starts_at` (cannot cross midnight).
  - Active periods must not overlap each other; touching times (e.g. `14:30` end and `14:30` start) are allowed. Inactive periods are ignored for overlap checks; reactivating a period runs the check again.
  - Overlap is validated both for per-field errors and again inside `SaveMealPeriods` under a `FOR UPDATE` property lock.
  - Every existing period for the property must be included in the submitted list. Leaving one out returns a stale-list error toast without writing.
  - Foreign period IDs fail validation (`meal_periods.{i}.id`) and cross-property routes return `404`.
  - Saved periods keep their IDs; names can move between rows in a single save.
  - No-op saves are not logged; real changes log `meal_periods.updated` with `before` and `after` snapshots.
- **Meal entitlements:**
  - Each inclusion covers `StartsOn.FirstDate(arrival)` through `EndsOn.LastDate(departure)` inclusive; if first > last, nothing is served.
  - Every guest counts; `guests < 1` or empty inclusions yield no rows.
  - Two inclusions for the same meal period merge their dates and never double-count a guest.
  - Resolver does not filter by `active`; inactive periods keep meals for existing bookings.
  - When arrival/departure times are supplied (boats mode): arrival day counts only if `arrivalTime < endsAt`; departure day counts only if `departureTime > startsAt`; middle days are untouched; times never add a meal outside the inclusion window.
- **Meal counts:**
  - Counts `confirmed`, `checked_in`, and `checked_out` stays only; excludes `cancelled`, `no_show`, `test_booking`, and day-use stays.
  - Splits each row into `Adults`, `Children`, and `Total` (`Adults + Children`).
  - Maximum date range is 31 days inclusive (`from` to `to`).
  - No stored totals; all counts are calculated at read time.

## Data

- `meal_periods`: `id`, `property_id` (FK to `properties` `ON DELETE RESTRICT`), `name` (`varchar(100)`), `starts_at` (`varchar(5)`), `ends_at` (`varchar(5)`), `active` (`boolean default true`), `created_at`, `updated_at`.
  - Property-scoped (`property_id` indexed with `(property_id, active, starts_at)`).
  - Case-insensitive unique index on `(property_id, lower(name))`.
  - Check constraints for `HH:MM` format, `ends_at > starts_at`, and `name = btrim(name) AND name <> ''`.
- Migration: `2026_12_08_000130_create_meal_periods_table`.

## Pages and routes

- `GET /p/{code}/settings/meal-periods` (`settings.meal-periods.edit`, `settings.manage`) → `Settings/MealPeriods.tsx` (adapted from Estatell `meal-periods-form.tsx`)
- `PUT /p/{code}/settings/meal-periods` (`settings.meal-periods.update`, `settings.manage`)
- `GET /p/{code}/reports/meal-counts` (`reports.show`, `reports.view`) → `Reports/Show.tsx`
- `POST /p/{code}/reports/meal-counts/export` (`reports.export`, `reports.view`) → CSV / PDF download

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestDefaultMealPeriodsExposeNamesTimesAndWindows` | `MealPeriodTest.php` | Default names, times, inclusion windows, `FromName` |
| `TestSeedMealPeriodsIsIdempotent` | `MealPeriodTest.php` | Seeds Breakfast/Lunch/Dinner once, preserves owner edits |
| `TestMealPeriodsPageListsScopedPeriodsByStartTime` | `MealPeriodTest.php` | Ordered by `starts_at`, property-scoped |
| `TestMealPeriodsSaveAddTouchingAndSwapNames` | `MealPeriodTest.php` | Adds Hi-tea in time order, allows touching ranges, swaps names, logs `meal_periods.updated` |
| `TestMealPeriodsValidationRules` | `MealPeriodTest.php` | All 10 validation cases + 2 overlapping new periods + max 12 |
| `TestMealPeriodsInactiveOverlapEditAndReactivation` | `MealPeriodTest.php` | Inactive ignored, edit keeps ID, edit/reactivate into overlap refused |
| `TestMealPeriodsDeactivateNoOpAndStaleList` | `MealPeriodTest.php` | Deactivate logs once, no-op unlogged, omitted period refused with toast |
| `TestMealPeriodsPermissionsAndPropertyScoping` | `MealPeriodTest.php` | `settings.manage` 403, cross-property 404, foreign period ID rejected |
| `TestMealPeriodsDatabaseConstraints` | `MealPeriodTest.php` | Postgres check constraints and case-insensitive unique index |
| `TestInclusionWindowEnums` | `MealEntitlementResolverTest.php` | `InclusionStart`/`InclusionEnd` dates, labels, options |
| `TestResolveMealEntitlementsCoreWindows` | `MealEntitlementResolverTest.php` | 2-night, 1-night, same-day, full board + Hi-tea, dedupe, zero guests, backwards window |
| `TestResolveMealEntitlementsTimeTrimming` | `MealEntitlementResolverTest.php` | Arrival/departure boundary trimming, middle days untouched, same-day both rules |
| `TestMealPlanLabelOrderingAndDeduplication` | `MealPlanLabel.php` | Orders by `starts_at`, deduplicates by ID |
| `TestMealCountsReportPermissionsScopingAndPresets` | `MealCountsReportTest.php` | `reports.view` 403, cross-property 404, 5 columns, 5 presets, 31-day max |
| `TestMealCountsReportRowsTotalsAndStatuses` | `MealCountsReportTest.php` | Oct 8–12 numbers (adults/children/total, dedupe, checked-out/confirmed/cancelled/no-show, inactive period) |
| `TestMealCountsReportEmptyStatesAndExports` | `MealCountsReportTest.php` | Other property empty state, CSV & PDF selected `row_keys` totals (`4, 2, 6`) |
| `TestMealCountsTimeTrimmingAndDayUseExclusion` | `MealCountsReportTest.php` | Boats time trimming (`20:30`/`06:30`) and day-use exclusion |

## Open questions

None.
