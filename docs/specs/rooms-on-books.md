# Rooms on books

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/22-reports/05-rooms-on-books.md`
- Code `app/Services/Reports/RoomsOnBooksReport.php`, `BookingChangesReport.php` and `RoomsOnBooksOverview.php`
- Tests `tests/Feature/Reports/RoomsOnBooksReportTest.php`

## What changes for short-term rentals

Count Roommah units. Bed bookings and day use follow their own feature rows. Use the existing property reports screen and export pipeline.

## Behaviour

Staff with reports access open Rooms on books in Revenue. Overview shows booking impact, 30-day pace, recent closed dates and pickup by length. On the books shows the day grid. Changes shows New bookings, Cancellations, Amendments and No-shows in separate sections. The day grid and Changes export through the report download controls.

## Rules

- Default the day grid to the business date and 14 subsequent dates. Default Overview and Changes to the business date. Dates and events belong to the current property and use its time zone.
- Confirmed, checked-in and checked-out nights count. Exclude cancelled, no-show and test stays. In-house means occupied the previous night. A named group contributes to group arrivals.
- Occupancy divides sold nights by units on sale. Complimentary nights count toward occupancy and stay out of the ARR denominator. Two paid nights at RM100.00 across five available units give 40.00% occupancy, RM100.00 ARR and RM200.00 booked unit revenue. Recompute ratios from the aggregate totals.
- Report the signed night and revenue impact of each booking change. Record before and after totals for new amendments in activity. Older amendment records without price snapshots leave their revenue impact blank.

## Data

Read scoped nights, stays, units, blocks, closed daily statistics and booking activity. Amounts and report totals are computed at read time. Existing ledger rows are unchanged.

## Pages and routes

Use `/p/{code}/reports/rooms-on-books` and its export endpoint. Supported tabs are `overview`, `on-the-books` and `changes`.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestRoomsOnBooksCountsPaidNightsAndMovements` | `RoomsOnBooksReportTest.php` | 40% occupancy, RM100 ARR and paid night totals |
| `TestRoomsOnBooksShowsSignedBookingChanges` | `RoomsOnBooksReportTest.php` | Signed changes by kind and scoped report |

## Open questions

None.
