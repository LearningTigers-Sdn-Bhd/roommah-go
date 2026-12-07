# Market segments

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/12-reservations/15-market-segments.md`, `docs/22-reports/01-core-reports.md` and `docs/22-reports/02-guest-list-and-daily-report.md`
- Code `app/Actions/Reservations/UpdateReservationMarketSegment.php` and the market segment catalogue actions
- Tests `tests/Feature/Reservations/MarketSegmentTest.php` and `UpdateReservationMarketSegmentTest.php`

## What changes for short-term rentals

Roommah stores the selection on the stay. Staff may switch off any segment. Archive is available only before a stay references the segment, following Roommah's rule for referenced settings. Estatell also allows archiving a segment referenced only by finished reservations.

## Behaviour

Staff with `settings.manage` manage the property list. There are no defaults. Staff with `reservations.manage` can set a segment while booking or set or clear it on an existing stay. A property with no available segments sees no selection field on the booking form.

Show the chosen segment on the stay page. Arrivals can include a Market segment column. Booking performance can group by market segment, using No market segment for stays with no selection.

## Rules

- Names are trimmed and unique within the property's unarchived list ignoring case, with a maximum of 50 characters.
- A new selection must be available and belong to the current property. A disabled selection remains visible on the original stay. Saving the existing selection is a no-op.
- Staff can change this metadata on completed and cancelled stays. The change does not affect pricing, ledger postings or closed daily statistics. Activity records the old and new values.
- Channels and guest-facing booking flows create stays without a market segment.

## Data

`market_segments` holds property, name, activation, archive time and timestamps. `stays.market_segment_id` references it and is optional. The migration does not assign a segment to existing stays.

## Pages and routes

`GET` and `POST /p/{code}/settings/market-segments`, `PUT` and `DELETE /p/{code}/settings/market-segments/{segment}`, and `PUT /p/{code}/stays/{stay}/market-segment`. A separate report grouping and the optional arrival column carry through exports.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestMarketSegmentCatalogue` | `MarketSegmentTest.php` | Case-insensitive names, activation, archive and scope |
| `TestStayMarketSegmentChanges` | `UpdateReservationMarketSegmentTest.php` | Booking, closed-stay edits, clearing, inactive selection and cross-property refusal |
| `TestMarketSegmentReportDimensions` | `MarketSegmentTest.php`, arrivals and performance docs | Only requested arrivals columns and market-segment summaries |

## Open questions

None.
