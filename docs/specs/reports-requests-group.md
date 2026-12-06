# Reports, guest requests, group mode, and staff navigation

**Scope:** Core and Port, from [features.md](../features.md) sections 03, 22, 25, and 37 and [decisions.md](../decisions.md) decisions 64–67.

**Status:** Implemented, pending live verification

## Reference behaviour

Paths below are relative to the sibling reference checkout.

| Area | Documentation and code | Tests |
| --- | --- | --- |
| Reports | `docs/22-reports/01-core-reports.md` through `06-report-charts.md`, `app/Services/Reports/`, including the `Has*` contracts | `tests/Feature/Reports/`, `tests/Feature/NightAudit/NightAuditHistoryReportTest.php`, `NightAuditPacketTest.php` |
| Guest requests | `docs/25-guest-requests/01-guest-requests.md`, `app/Actions/GuestRequests/` and `app/Services/GuestRequests/` | `tests/Feature/GuestRequests/GuestRequestActionsTest.php`, `GuestRequestNotificationsTest.php`, `GuestRequestPageTest.php` |
| Group mode | `docs/03-staff/04-property-groups.md`, `05-group-mode.md`, `app/Services/Group/` | `tests/Feature/Group/`, `tests/Feature/Staff/PropertyGroupAccessTest.php` |
| Document PDF | `docs/13-folio/06-folio-invoice.md`, `docs/16-registration/04-signing-flow.md`, `docs/37-owner-statements/05-owner-portal.md` and `07-owner-payments.md` | `tests/Feature/OwnerStatements/OwnerStatementPortalTest.php` and `OwnerPayoutsTest.php` |
| Owner statements | `docs/37-owner-statements/02-calculation.md`, `app/Services/OwnerStatements/`, PR 311 | `tests/Feature/OwnerStatements/CalculatorTest.php` and `IssueOwnerStatementTest.php`. Decision 67 supplies the Free Stay rule. PR 311 did not implement Free Stay. |

## Property reports

Staff with `reports.view` open the index and individual reports under `/p/{code}/reports`. Each report defines its columns, date filters and range limit. Render them in one report layout with a title, property, filters, sections, totals, breakdowns, notes and a print view. Paginate large tables. Calculate totals and chart points over the full filtered result and apply the same filters in downloads. Report sources and limits are as follows.

| Reports | Sources and date rules |
| --- | --- |
| Arrivals, departures, checked-out | Property stays, units and guests. Filter on the relevant arrival, departure or checkout date. Limit to 31 days. |
| In-house | Stays and stay nights for one business date. Apply the reference rules for arrivals, departures and occupied nights around that date. |
| Occupancy, history and forecast | Closed-date statistics and the open-date calculation. History and forecast adds posted charges plus scheduled charges for unposted nights. Omit closed dates with no statistics. Limit to 366 days. |
| Revenue by code, daily revenue, daily charges, tax | Signed property ledger movements by posting date. Corrections count on the date posted. Limit daily charges to 31 days and summaries to 366 days. |
| Payments | Payment and refund activity by posting date, up to 366 days. Completed receipts and refunds contribute signed amounts. Summarise by method or staff. |
| Outstanding balance, deposit liability | Signed folio balance as of one business date. Amounts owed and credits belong in their respective reports. Compute the balance from lines through the cutoff. |
| Folio ledger | Signed ledger lines by posting date, up to 31 days. Filter by a property transaction code. |
| Booking changes, booking performance | Property stay creation and audited changes. Performance groups by booking date and booking dimensions. Limit to 366 days. |
| House status, housekeeping log and tasks | Property units, stay nights, blocks, cleaning status history and tasks. House status and tasks use one date. The log uses a bounded date range. |
| Night audit history and packet | Audit runs and nightly snapshots. History covers up to 366 days. The portrait packet uses one completed audit on a closed business date. It includes the closure details, statistics, revenue, payments, steps and open and resolved exceptions. |
| Activity log | Property activity by event time, paginated with an ID tie-breaker. Expose only safe fields. Staff membership alone does not scope an entry. |

Keep the police, non-national guests and tourism-tax reports. Preserve document masking and `reports.view-documents` wherever those reports expose identity numbers. Exclude boat manifests, meal counts, facility bookings and agent payments from this build.

Occupancy and history and forecast charts show occupancy, ADR, RevPAR and room revenue or charges. Group points by day through 62 days and by month thereafter. Recalculate ratio points from summed numerators and denominators. Style forecast bars distinctly. The revenue chart ranks transaction codes and shows period totals. Fill empty revenue periods with zero. Corrections can produce negative bars. Use labelled SVG bars with exact values available to readers and the table as the accessible data view.

Use set-based property queries. Add indexes that match the property and date predicates where existing indexes are insufficient. Start migrations at `2026_12_06_000032` and register them explicitly. Treat date-only inputs as property business dates. Convert timestamp ranges using the property's time zone and a half-open interval through the next local midnight.

## Exports and document PDFs

Make CSV and PDF available for every in-scope report. Use the visible report headings and the same authorised result, including totals. Stream UTF-8 CSV and pass every CSV cell through `SanitizeCSVCell`. A leading tab or carriage return is unsafe. Formula markers `=`, `+`, `-` and `@` are unsafe at the start or after leading spaces or tabs. Prefix unsafe cells with an apostrophe and preserve the original cell contents. Record `report.exported` for both formats with the report key, format, date filters, row count and relevant identity access. Keep cell values and identity numbers out of the log.

Use one PDF renderer in `integrations/` with embedded Geist TTF fonts. Use `github.com/signintech/gopdf` v0.38.7 and its two approved indirect modules under decision 68. Use the authorised read data for a folio invoice, a signed registration card, an issued owner statement and a payout voucher. Render the registration signature and frozen card snapshot, use the issued statement snapshot, and use the payout's masked bank snapshot. Apply the same permission and resource scope as the corresponding read page for each download.

## Guest requests

Open requests through staff `/p/{code}/requests` or the guest app's existing signed stay access. Staff choose a stay or a unit in the current property. Guest submissions derive property and stay from the signed link. A request records type, source, details, current status, assignee and business dates. Housekeeping and maintenance need a checked-in stay when attached to a stay. Complaint and other requests also accept checked-out stays. Resolve unit assignment from the stay and reject a unit mismatch.

| Action | Rule |
| --- | --- |
| Open | Create an Open request with the server timestamp, current business date and optional staff opener. |
| Assign or unassign | Open or In progress. The assignee must be an active property member with `guest-requests.resolve`. |
| Start | Open to In progress. |
| Resolve | Open or In progress to Resolved. Set resolver, time, business date and optional note. |
| Cancel | Open or In progress to Cancelled, with a required reason. Record who cancelled and when in activity. |
| Reopen | In progress or Cancelled can return to Open. A Resolved request can reopen only during its resolution business date. Clear the resolution fields when it reopens. |

Record transition timestamps in the activity log and keep the current resolution fields on the request. Lock property-scoped rows during changes and treat repeated successful transitions as no-ops. Notify active eligible staff on guest intake and notify the new assignee when somebody else assigns the request. Respect existing notification preferences and dispatch after commit. Use `guest-requests.view`, `guest-requests.manage` and `guest-requests.resolve`, with a role backfill for existing staff. Owner, Manager and Front desk get all three. Housekeeping gets View and Resolve.

## Group mode

Use `/g/{group}` for staff with active memberships in at least two Live properties in that group. Build a property set for each surface using the permission for that surface, before loading any rows or aggregates. Reject a reservation peek outside the allowed set with 404. Show guest identity only where the role has `guests.view`. Apply the same scope to exports and to links offered by the server.

| Surface | Behaviour |
| --- | --- |
| Dashboard | Today's operational figures per permitted property, group headline figures and the occupancy and revenue outlook. Use each property's own business date. |
| Forecast | One to 24 months, six by default. Combine actuals and scheduled activity, compare with closed dates last year and cache each property's months for 30 minutes under an input version. Invalidate the version when the business date, supply, stays, prices, add-ons, ledger or tax inputs change. |
| Reports | Performance by property or by date, booking changes, and eligible property reports. Sum counts and recompute ratios. Sum money only when the contributing properties use one currency. |
| Timeline | Read-only property calendars with a 14-day default and a maximum of 31 days. Use existing stay and inventory reads and property-specific permissions. |
| Reservations | Search and filter the allowed stays, page the result and open a permission-checked detail from the list, timeline and eligible report rows. |
| Table export | Download the filtered forecast, performance, property reports and reservations. Use property headings, the screen's column order and totals where applicable. Use landscape A4 for group PDFs. |

## Free Stay

A stay marked owner use or complimentary has zero room revenue. Show one statement line for the stay with the nights falling inside the statement period and RM0 room revenue. Charge zero management fee and platform commission. Pass the attributable cleaning and consumable costs to the owner. Keep the nights in operational occupancy and count them as blocked supply for revenue-per-night figures. Do not rewrite closed daily statistics or issued statements. Keep ordinary paid-stay ledger and statement arithmetic in `numeric.Decimal`.

Attach cleaning and consumables to a specific stay using optional `property_costs.stay_id`. The cost retains its property and unit. Validate both against the referenced stay. An owner-use stay requires the owner who used it and charges that owner the full expense. A complimentary stay splits the expense by ownership percentage using the normal unit cost allocation. Each owner's stay line lists the costs charged to them. Active owners may be selected for owner use when they hold the assigned unit for every booked night. A linked expense uses its date within the stay, or the nearest stay night when the expense falls outside that window. The statement applies the ownership effective on that night. See decisions 69 and 70.

## Fonts and navigation

Self-host Geist and Geist Mono WOFF2 from the [Geist v1.9.2 release](https://github.com/vercel/geist-font/releases/tag/v1.9.2) under `public/fonts` with the OFL licence. Use tabular figures in money and count columns. Remove the font CDN and Instrument fonts. Staff navigation uses a left sidebar with Today, Calendar, Units, Guests, Finance and Reports, with Settings at the bottom. Use the same server-filtered destinations in a phone-width drawer. Eligible staff can open All properties from the property switcher and return to a single property from group mode.

## Verification

| Roommah tests | Reference cases and expected coverage |
| --- | --- |
| `tests/feature/reports` | Date and property filtering, original report arithmetic and status cases, chart points matching totals, export audit and permissions, and spreadsheet guards for leading spaces, tabs and carriage returns. Use reference values for posted amounts, refunds, credits and reversals. |
| `tests/feature/guestrequests` | Staff and signed guest intake, stay status rules, assignment and transition timestamps, closed-date refusal, activity, permission backfill, and notification recipients. |
| `tests/feature/group` | Every surface and export excludes properties outside the group, without an active membership or without the relevant permission. Verify counts and ratios, mixed currency, forecast cache invalidation and a 404 for an unauthorised peek. |
| `tests/feature/owners` and `tests/feature/ledger` | RM0 statement revenue for owner use and complimentary stays, zero fee and commission, cleaning and consumable costs, operational occupancy and blocked revenue supply, existing paid-stay fixtures, and sealed periods. The 60/40 co-owner fixture allocates RM100 of owner-use costs as RM100 and RM0 and RM100 of complimentary costs as RM60 and RM40. |
| Existing document test packages | PDF responses contain the permitted document content. Check signature, frozen statement amounts, masked payout details and cross-property or cross-owner refusals. |

Run the repository checks before each area commit. Verify charts, print layout, font loading and keyboard navigation in a signed-in browser at desktop and phone widths. Inspect representative PDFs, including a multi-page table and a signed registration card.
