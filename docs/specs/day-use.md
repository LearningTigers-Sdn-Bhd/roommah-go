# Day use

**Scope:** Port ([feature list](../features.md))

**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs — `docs/12-reservations/10-day-use.md` `docs/10-availability/01-availability-service.md` and `docs/18-front-desk/01-check-in-and-check-out.md#check-out-as-day-use`.
- Code — `app/Services/Availability/`, `app/Actions/Catalogues/SeedDayUseTaxes.php` and `app/Actions/Catalogues/UpdateDayUseTaxes.php`.
- Tests — `tests/Feature/Reservations/{AddDayUseUnit,DayUseBookingForm,DayUseReads,PastDayUse}Test.php`, `tests/Feature/Availability/{DayUseAvailability,DayUseSchema,FreeUnits}Test.php`, `tests/Feature/Rates/{DayUsePricing,DayUseRatePlan,DayUseRates}Test.php`, `tests/Feature/Catalogues/{DayUseTransactionCode,RoomRevenueDayUse}Test.php`, `tests/Feature/Folio/DayUseScheduledFolioTest.php`, `tests/Feature/FrontDesk/{DayUseFrontDesk,WalkInDayUse,CheckOutAsDayUse}Test.php`, and `tests/Feature/NightAudit/DayUseNightAuditTest.php`.

## What changes for short-term rentals

Staff sell one whole unit for a same-day block. Use the existing Roommah booking, folio and cleaning workflow. Public, channel and company portal booking remain overnight. Day packages, dorm beds sold individually and hourly facility bookings are outside this spec.

## Behaviour

Staff with reservation management permission pick Day use, a date, a start, hours and a specific unit. The server offers eligible hours and free units and rechecks both on save. Staff can select a day-use plan or enter a price on a public nightly plan for the unit type. The resulting stay uses the normal guest, add-on, folio and front desk actions.

Staff can check in on the business date, move to a free unit of the same type with a reason, cancel, record a no-show or reinstate subject to availability. Checkout marks the unit dirty and queues its normal turnover. If it happens before the booked end, another day-use booking may start at the half hour of checkout. An overnight assignment may take the vacated unit immediately.

For a walk-in on the business date, staff can save a guest as in house or already checked out. A guest who already left requires an actual end and full payment. Staff with past-stay access can record a completed day use from go-live onwards and settle it on the current business date. An overnight guest who arrived today can check out as day use before midnight, as long as no nightly charge has posted.

## Rules

- Staff bookings start on the hour or half hour and run for whole hours ending before midnight. A planned block must fit the plan limits and sold-between window and have a dated hour price. Stop sell applies with the existing staff override.
- A four-hour price of MYR 100.00 has MYR 8.00 tax when DAY_USE has 8% SST. Tourism tax is absent by default. An override of MYR 80.00 keeps the hours and unit rules and survives reinstatement. Entered price supports MYR 150.00 or an explicit MYR 0.00.
- Check-in posts the block to the normal unit revenue destination with key `dayuse:{stay_id}`. Scheduled charges use the same tax and routing logic. Dated one-off extras post at check-in. Nightly extras and automatic extensions do not apply.
- Day use consumes no nightly inventory. An overnight arrival, departure or stay-through can still conflict with the block on a specific unit. Maintenance blocks and active holds also apply.
- Day-use bookings and rate plans are available for whole-unit selling. A day-use booking requires at least one adult.
- Night audit reports missed arrivals and overdue departures. Day use contributes no room nights, nightly revenue, ADR or RevPAR.

## Data

`stays` stores the typed stay kind, booked local time window, vacated time and decimal block amount alongside the existing dates, unit, status and plan. The active interval uses the stay status, so cancellation does not need a second release state. `rate_hour_prices` holds a decimal amount for each dated rate and whole hour count. The database excludes overlapping active blocks on one unit. Day-use revenue uses the existing transaction code, tax links and immutable folio lines. Night audit freezes the sold count and net revenue with the daily statistics.

## Pages and routes

Use the staff stay creation and detail pages, existing availability and front desk routes, rate settings and the catalogue taxes page. Roommah's existing components supply the form and summaries.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestDayUseHourPricesAndOvernightBoundary` | AddDayUseUnitTest, DayUseAvailabilityTest, DayUsePricingTest | Prices of 60.00 through 140.00, sold window, boundary conflict, cancellation and unchanged night count |
| `TestDayUseScheduledChargeCheckInCheckoutAndTaxes` | DayUseScheduledFolioTest, RoomRevenueDayUseTest, DayUseFrontDeskTest | 100.00 plus 8.00 SST, one posting, separate statistics and cleaning turnover |
| `TestDayUsePastStayAndEarlyVacancy` | PastDayUseTest, DayUseFrontDeskTest | 150.00 posted on the open date for the actual service date, and 80.00 retained after an early checkout |
| `TestDayUseWalkInAndSameDayConversion` | WalkInDayUseTest, CheckOutAsDayUseTest | Full payment of 150.00 and conversion at 80.00 with the nightly inventory released |
| `TestDayUseAuditLeavesOverdueStayAndNoNightCharge` | DayUseNightAuditTest | Overdue exception with the original stay and no nightly charge |
| `TestDayUseCancellationFeeAndReinstatementKeepEnteredPrice` | DayUseFrontDeskTest | A 50% fee is 50.00 on a 100.00 block and reinstatement preserves the price |

## Decisions made

- Keep the existing stay unit and status as the source of truth for the interval. Store minutes since local midnight so availability and checkout can compare half-hour boundaries directly.
- Initialize the independent DAY_USE tax selection from percentage room taxes on first setup. Staff may edit it even if they sell solely at entered prices, as covered by Estatell's `RoomRevenueDayUseTest`.
- Use the property's default arrival and departure times for overnight comparison where Roommah has no per-stay time override.

- Use the existing staff reservation permission and require payment permission for an immediate collection. The same-day conversion form can take cash and uses the existing folio for other settlement.
- Rate-plan inclusions are maintained by the packages and inclusions work. Entered prices charge the day-use code directly and recurring nightly add-ons are refused.
- Day-use plans are configured from Rate plans. Hour prices can be set for a date range. Public booking and channel mapping exclude these plans.
- The staff form records one day-use stay per booking. Group booking and guest lobby self-booking are separate surfaces.
- Arrivals, departures and in-house reports show the day-use hours in the departure cell. This preserves the existing movement-report column order.

## Open questions

None.
