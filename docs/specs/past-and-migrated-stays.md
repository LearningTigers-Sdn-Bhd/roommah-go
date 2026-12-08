# Past and Migrated Stays

**Module:** Reservations
**Status:** Built
**Estatell references:**
- Doc: `../estatell/estatell/docs/12-reservations/12-past-and-migrated-stays.md`
- Code: `../estatell/estatell/app/Actions/Reservations/CreatePastStay.php`, `CreateMigratedStay.php`, `CreateOldStay.php`
- Tests: `../estatell/estatell/tests/Feature/Reservations/CreatePastStayTest.php`, `CreateMigratedStayTest.php`, `CreateOldStayTest.php`

## Rules

1. **Go-live date.** Defined as the property's earliest `business_dates.date` (falling back to `properties.business_date` when no business date rows exist). Nights before the go-live date are **never charged**: `PostNightCharge`, `PostMissedNights`, night audit, and scheduled folio rows refuse or exclude any night with `date < go_live`.
2. **Nights before go-live without a rate (`QuoteStayWithGoLive`).** Nights strictly before `go_live` without a configured daily rate price at `0.00` so migrated and old stays can be saved without backfilling historical rates. Nights on or after `go_live` still refuse missing rates (`ErrRateMissing`).
3. **`PostMissedNights` & late-arrival catch-up.** Posts every unposted night of a stay with `go_live <= night.date < business_date` using `posting_date = business_date`, `service_date = night.date`, and idempotency key `night:{stay_night_id}`, plus any due scheduled add-ons before `business_date`. Checking in a stay via `TransitionStayStatus` also invokes `PostMissedNightsTx` so late arrivals catch up missed nights automatically.
4. **Past stay (`CreatePastStay`).**
   - `go_live <= arrival_date < business_date` (`ErrArrivalNotPast`, `ErrArrivalBeforeGoLive`).
   - Still in house: `departure_date > business_date` (`ErrDepartureNotAfterToday`).
   - Already checked out: `departure_date <= business_date` (`ErrDepartureAfterToday`).
   - Requires an explicit unit pick (`ErrPastStayUnitRequired`) and non-empty reason (`ErrPastStayReasonRequired`). Checks unit availability across the whole stay, skips booking restrictions.
   - Checks in with `checked_in_at = asOf(arrival_date, arrival_time|"15:00")` and posts missed nights via `PostMissedNightsTx`.
   - When `already_checked_out` is true: checks out with `checked_out_at = asOf(departure_date, departure_time|"11:00")`, leaves the folio **Open** with its balance (no balance check), and does **not** create a dirty housekeeping turnover task.
   - Logs `reservation.past_stay_created`.
5. **Migrated stay (`CreateMigratedStay`).**
   - Allowed only inside the property's migration window (`ErrMigrationWindowClosed`).
   - `arrival_date < go_live` (`ErrArrivalNotBeforeGoLive`).
   - Still in house: `departure_date > business_date`. Already checked out: `go_live <= departure_date <= business_date` (`ErrDepartureBeforeGoLive`, `ErrDepartureAfterToday`).
   - Checks in with `asOf`, posts only nights in `[go_live, business_date)`, and checks out with `asOf` (leaving folio Open, no dirty task) when `already_checked_out` is true.
   - Old folio mode:
     - `one_amount` (default): empty/zero posts nothing; non-zero signed amount posts an opening balance line (`service_date = go_live`, `posting_date = business_date`, `folios.legacy_number`).
     - `copy_line_by_line`: creates the stay's folio with no opening line and redirects to `/stays/{stay}/old-folio`.
   - Logs `reservation.migrated_stay_created`.
6. **Old stay (`CreateOldStay`).**
   - Allowed only inside the migration window (`ErrMigrationWindowClosed`).
   - `arrival_date < go_live` and `departure_date < go_live` (`ErrArrivalNotBeforeGoLive`, `ErrDepartureNotBeforeGoLive`).
   - Checks in and out with `asOf` timestamps, posts **no** folio lines, creates the unit folio and closes it at `0.00` **without issuing an invoice number** (no invoice sequence gap), creates no dirty housekeeping task, and logs `reservation.old_stay_created`.
7. **Permissions & scoping.** All endpoints require both `reservations.manage` and `folio.manual` and an active live property (`EnsurePropertyIsLive`). When the migration window is closed, `GET /stays/migrated` and `GET /stays/old` redirect to `/stays/past`.

## Routes

- `GET /p/{code}/stays/past` (`stays.past.create`)
- `GET /p/{code}/stays/migrated` (`stays.migrated.create`)
- `GET /p/{code}/stays/old` (`stays.old.create`)
- `POST /p/{code}/stays/past` (`stays.past.store`)
