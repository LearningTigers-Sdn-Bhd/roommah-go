# Dashboard performance

**Scope:** Port ([feature inventory](../features.md))

**Status:** Done

## Source in Estatell

- Docs `docs/18-front-desk/06-dashboard-performance.md`.
- Code `app/Services/Dashboard/PerformanceSummary.php` and `PerformancePeriod.php`.
- Tests `tests/Feature/FrontDesk/PerformanceSummaryTest.php` and `PerformancePeriodTest.php`.

## What changes for short-term rentals

Use the Roommah Occupancy report's unit-night rules and property currency. Lead time uses the original group creation time for grouped stays and the stay creation time for single stays.

## Behaviour

- Staff with `reports.view` can open Performance. It is the initial tab for those staff. Today remains available to staff with `reservations.view`.
- Presets and whole past months use the property's business date. The KPI cards show current and comparison figures. Channel mix groups booked nights by source and source type. Lead time shows four booking windows.
- The audit alert appears on both tabs. Performance metrics load after the initial page. The Today data loads only on Today.

## Rules

- Use the Occupancy report's actual and open-date rows. Day use contributes to lead time only. Decimal room revenue drives ADR and RevPAR.
- The reference has 10 units and 6 sales at RM600.00, 10 and 3 at RM250.50, then 4 and 1 at RM180.00. The combined figures are 41.67% occupancy, RM103.05 ADR and RM42.94 RevPAR.
- Comparing 10 available and 5 sold at RM500.00 with 8 available and 2 sold at RM80.00 gives a 25-point occupancy increase, a 150% ADR increase and a 400% RevPAR increase.
- Hide values without meaningful underlying data. Exclude cancelled, no-show and test bookings. Exclude walk-ins from lead time and clamp negative lead times to zero.
- Channel mix estimates shares by night. Round to whole percentages that total 100%.

## Data and routes

The tab reads property-scoped statistics, stays, nights and booking sources. It writes no data. Open it at `GET /p/{code}/dashboard?tab=performance&period=7d`, or pick a whole past month with `month=YYYY-MM`.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestDashboardPerformanceMatchesOccupancyReport` | `PerformanceSummaryTest.php`, occupancy, ADR and RevPAR equal the Occupancy report totals | Same availability, booking and revenue figures across closed and open dates |
| `TestDashboardPerformanceTabsAndPeriods` | `PerformancePeriodTest.php` and permission case in the feature doc | Access, default tab, previous month clamping and invalid month |
| `TestDashboardPerformanceComparesPeriodTotals` | `PerformanceSummaryTest.php`, comparison and lead time difference | Comparison across the same fixture totals and lead times |
| `TestDashboardPerformanceLeadTime` and `TestDashboardPerformanceChannelMix` | `PerformanceSummaryTest.php`, lead time and channel mix | Local dates, walk-in and cancellation filtering, eight nights at RM100.00 each and exact shares |
