# Facilities and events

**Scope:** Port (from [features.md](../features.md), section 33)
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/33-facilities/01-overview.md` to `07-activities.md`, and the facility bookings part of `docs/22-reports/01-core-reports.md`.
- Code (read for behaviour only):
  - `app/Actions/Facilities/` (`CreateFacility`, `UpdateFacility`, `ReorderFacilities`, `ChangeFacilityKind`, `AddFacilitySessions`, `SaveFacilitySession`, `DeleteFacilitySession`, `BookFacility`, `UpdateFacilityBooking`, `CancelFacilityBooking`, `CancelFacilityBookings`, `PostFacilityBooking`, `PostFacilityCharges`, `SaveFacilityGuide`, `SaveFacilityBoat`, `DeleteFacilityGuide`, `DeleteFacilityBoat`, `AssignFacilitySlotCrew`)
  - `app/Actions/Events/` (`CreateEvent`, `UpdateEvent`, `ConfirmEvent`, `CancelEvent`, `CompleteEvent`, `ReopenEvent`, `PostEventCharge`)
  - `app/Enums/FacilityRateBasis.php`, `FacilityBookedBy.php`, `FacilityKind.php`, `FacilityBookingStatus.php`, `EventStatus.php`
  - `app/Services/Facilities/FacilityAvailability.php`, `FacilityBookingCharge.php`, `FacilityTimeline.php`, `ActivityRunSheet.php`
  - `app/Services/Reports/FacilityBookingsReport.php`
- Tests (the expected results):
  - `tests/Feature/Facilities/FacilitySettingsTest.php`, `FacilityKindTest.php`
  - `tests/Feature/Facilities/FacilityBookingTest.php`, `PrivateFacilityBookingTest.php`, `ReservationFacilityBookingTest.php`
  - `tests/Feature/Facilities/PostFacilityChargesTest.php`
  - `tests/Feature/Events/EventActionsTest.php`, `EventPagesTest.php`
  - `tests/Feature/Facilities/FacilityTimelineTest.php`, `ActivityCrewTest.php`, `ActivitySessionTest.php`
  - `tests/Feature/Reports/FacilityBookingsReportTest.php`

## What changes for short-term rentals

- **Reservation is a stay.** Estatell books facilities on a reservation and picks one of its folios. Roommah books on a **stay** (one unit). Charge to lists the stay's own folio (created on save when it has none) and the Open master and third-party folios of its stay group. The default is the folio the stay's routing rules send the facility charge to. New third-party folios are made on the group folios page, not in the Sheet.
- **Code lives in `actions/ledger`.** The night audit posts facility charges, and the audit lives in `ledger`. Settings, bookings, events and event folios share that package (`facility_*.go`, `event_*.go`). The report and the activity run sheet live in `actions/reports` and `actions/operations`.
- **Times are `HH:MM` text**, as meal periods (decision in [meals.md](meals.md)).
- **Event numbers** are `EV-{property code}-{00001}` from `document_sequences` kind `events`. Event folios take the normal folio number.
- **New event page** creates the event and its folio only. Facility lines are booked on the event page with the same Sheet. The payer is an existing guest, a new guest (name and phone), or a company.
- **Timeline** is Roommah's Calendar. Facilities show in their own section under the room grid, with the same date columns. Cells show the most Confirmed booked at one time over How many, or a Tentative count.
- **Activity Calendar** opens on the Week board (Monday to Sunday, rows by start time, with a "No guide" or "No boat" warning on booked sessions). `?view=day` shows the run sheet with guide and boat picks. Both list each session's participants.
- **Boats** are the Facilities module's own `facility_boats` (Estatell decision 4 in `07-activities.md`). They do not use Transportation's vessels.
- **E-invoices:** staff issue one from a closed event folio. The buyer is the paying guest, or the paying company with its TIN, registration number and billing address. Closed event folios without one join the monthly summary. An active e-invoice blocks reopening the folio.
- **Not ported:** tours booked from day packages (`BookTour`) and package activities on facilities (`BookPackageActivities`), since Roommah's package activities live in `stay_package_activities` without a facility; the event booking summary print; the owner search of the Timeline For step (staff book from the stay or event page).

## Behaviour

1. A platform administrator turns on the `facilities` feature per property. While it is off every route below is 404 and the night audit step does nothing. Data is kept.
2. Staff with `settings.manage` add facilities at Settings › Facilities and activities at Settings › Activities. Each has Booked by (Item or Person), How many, a rate (or Charge by hand), Per (day, session, hour, each), an optional private price (Person only), Taxes and an Available switch. An activity also has Needs a guide and Needs a boat. Saving creates or updates the facility's own charge item (category `facility`) in one transaction. ↑ ↓ reorder the available rows of one kind. Sessions are added as a range split into back-to-back slots, edited one at a time and deleted. Move to Activities or Facilities changes the kind, refused while a live booking is today or later.
3. Staff with `events.manage` create an event (name, dates, Tentative or Confirmed, payer, notes) and get one event folio. The event page shows the folio (post charge, record payment, reverse, close, reopen) and the bookings. Edit, Confirm and Cancel sit on the page.
4. Staff with `facilities.book` book on a stay (stay page › Activities & facilities) or an event (event page) with one Sheet. The server quotes price, tax, refusals and Tentative holds. Rows offer Edit, Post now (`folio.post-charge` too) and Cancel.
5. The night audit posts every Confirmed booking with a price dated on or before the business date that has no line. Tentative bookings and closed folios become `facility` exceptions; Post now or Dismiss resolves them.
6. Calendar shows the Facilities section. Reports › Activities & facilities lists bookings by date, facility and time, Tentative and Confirmed by default.
7. Staff with `reservations.view` open Activity Calendar for a date. Each activity session and each other-time booking is a row with booked / How many and its participants, with Guide and Boat pickers for staff with `facilities.book`. Settings › Activities has Guides and Boats tabs.

## Rules

- **Clash check:** at every moment of the range, Confirmed quantity plus this booking is at most How many. Times touch without overlapping (09:00–18:00 and 18:00–23:00). Tentative never blocks; it warns. A private booking takes the whole capacity. `facility_full` names the facility.
- **Price:** charge = `unit_amount` × rate quantity, plus the charge item's taxes. Item facility: Hour = hours rounded up × items, Day and Session = items, Each = items. Person facility: Day, Session and Hour once for the group, Each per person. Private: once at the private price.
  - Hour, Person, 09:00–11:30, 4 people = 3; Each = 4; Day = 1; breakdown "3 hours".
  - Hour, Item, 09:00–11:00, 3 items = 6, breakdown "3 items × 2 hours"; Session, 2 items = 2; Each, 1 item breakdown "1 item".
  - Riverside Hall 1,500.00 per day: a booking copies 1500.00. A negotiated 1200.00 is kept and logs `facility_bookings.price_changed` with `list_price` 1500.00 and `price` 1200.00. A facility charged by hand saves no price even when one is sent.
  - River Safari, 12 places at 120.00 per person, private price 700.00: a private booking of 6 saves 700.00, charges 1 unit, breakdown "Private · 6 people", and then a shared booking of 1 is `facility_full`. A private booking with 2 already booked is `facility_full`; with no private price it is `facility_private_not_offered`.
- **Posting:** one charge line and its tax children, key `facility:{booking id}`, source `facility_booking`, description `{facility} · {from}–{to}`, service date the booking date. Posting before the date uses the business date and adds the date ("Riverside Hall · 18:00–23:00 · 15 Oct"). Hall 500.00 per day with 8% exclusive tax posts 500.00 and 40.00. A second post writes nothing ("This booking is already on the folio."). A posted booking changes only notes and children. Cancel reverses the line through the existing reversal (`reverse:{line id}`, -500.00); a closed folio refuses it (`folio_not_open`).
- **Capacity by person:** capacity 20: 12 at 09:00–11:00 and 20 at 11:00–13:00 both fit; 9 or 8 at 10:00–12:00 is full; 8 at 10:00–10:30 fits.
- **Refusals:** `facility_inactive`, `booking_outside_event`, `event_not_open`, `facility_session_not_found`, `folio_not_open`, `folio_not_of_owner`, `stay_not_live`, `facility_booking_cancelled`, `facility_booking_posted`, `facility_booking_tentative`, `facility_charged_by_hand`. Children cannot exceed quantity; Item bookings save 0 children.
- **Events:** Tentative → Confirmed or Cancelled; Confirmed → Completed or Cancelled; Completed → Confirmed. An event starting on or before the business date cannot be Tentative. Confirm runs the clash check for each Tentative booking in turn and confirms nothing on a refusal. Cancel cancels every booking (reversing posted lines on Open folios). Closing the event folio completes a Confirmed event; reopening it confirms it again. New dates must keep live bookings inside. Completed and Cancelled events cannot be edited.
- **Event folio payments:** Advance before `starts_on`, Settlement from it; Security deposit refused. Foreign-only taxes on event charges follow the payer guest's nationality; a company payer or a guest with no foreign nationality pays none.
- **Guides and boats:** names unique per property among rows not deleted, ignoring case. A slot (facility, date, times) has at most one guide and one boat; Not set for both deletes the row. Refusals `guide_not_found`, `boat_not_found`, `no_slot`. Delete is refused while a session from the business date on uses the row.

## Data

One migration, `2026_12_09_120000_create_facilities_and_events`. Every table carries `property_id` with composite foreign keys so rows never cross properties.

- `facilities`: kind, name, booked_by, capacity (> 0), charge_item_id (unique), rate_basis, private_amount `numeric(12,2)` null, needs_guide, needs_boat, position, active. Unique `(property_id, lower(name))`.
- `facility_sessions`: facility_id, starts_at, ends_at (`HH:MM`). Unique `(facility_id, starts_at, ends_at)`, `ends_at > starts_at`.
- `events`: number (unique per property), name, payer_guest_id or payer_company_id (exactly one), starts_on ≤ ends_on, status, notes, cancelled_at/by.
- `folios.event_id`: exactly one of stay, master group, third-party group or event. One active folio per event.
- `facility_bookings`: facility_id, stay_id or event_id (exactly one), folio_id, booking_date, starts_at < ends_at, quantity > 0, 0 ≤ children ≤ quantity, private, unit_amount ≥ 0 or null, status, notes, created_by, cancelled_at/by. Index `(facility_id, booking_date)`.
- `facility_guides`, `facility_boats` (soft delete), `facility_slot_crews` (unique slot, guide or boat set).
- `night_audit_exceptions.facility_booking_id`.
- Permissions `events.view`, `events.manage`, `facilities.book` for the owner, manager and operations roles.
- Money is `numeric.Decimal`. Ledger lines are never edited; postings use the `facility:{id}` key; balances come from the ledger.

## Pages and routes

All need the `facilities` feature (`guards.RequireFeature`).

| Route | Permission | Page |
| --- | --- | --- |
| `GET/POST /p/{code}/settings/facilities`, `/settings/activities` | `settings.manage` | `Settings/Facilities/Index` |
| `GET/PUT …/{facility}`, `PUT …/order`, `POST …/{facility}/kind` | `settings.manage` | `Settings/Facilities/Show` |
| `POST/PUT/DELETE …/{facility}/sessions[/{session}]` | `settings.manage` | |
| `GET/POST/PUT/DELETE /settings/activities/guides[/{guide}]`, `/boats[/{boat}]` | `settings.manage` | `Settings/Facilities/Crew` |
| `GET /p/{code}/events`, `GET /events/{event}` | `events.view` | `Events/Index`, `Events/Show` |
| `GET /events/new`, `POST /events`, `PUT /events/{event}`, `POST /events/{event}/confirmation`, `POST /events/{event}/cancellation` | `events.manage` | `Events/Create` |
| `POST /events/{event}/charges`, `/payments`, `/lines/{line}/reversal`, `/closure`, `/reopening`, `/city-ledger` | folio / city-ledger permissions | |
| `GET /stays/{stay}/facilities` | `reservations.view` | `Stays/Facilities` |
| `POST /facility-bookings`, `/facility-bookings/quote`, `PUT /facility-bookings/{booking}`, `POST …/{booking}/posting`, `POST …/{booking}/cancellation` | `facilities.book` (+ `folio.post-charge` to post) | |
| `GET /activities?date=` | `reservations.view` | `Operations/Activities` |
| `PUT /activities/{facility}/crew` | `facilities.book` | |
| `GET /reports/facility-bookings` | `reports.view` | `Reports/Show` |

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestFacilityRateQuantities` | `FacilityBookingTest` (hourly, by item) | 3, 4, 1, "3 hours"; 6, 2, 1, "3 items × 2 hours", "1 item" |
| `TestFacilitySettings*` | `FacilitySettingsTest`, `FacilityKindTest` | Charge item follows, unique name, booked_by lock, reorder, sessions range, kind move |
| `TestItemFacilityClashAndTouchingTimes` | `FacilityBookingTest` | 1500.00 copied, `facility_full`, touching fits |
| `TestPersonFacilityCapacity` | `FacilityBookingTest` | 12/20/9/8/8 |
| `TestTentativeAndConfirmEvent` | `FacilityBookingTest` | Tentative never blocks, Confirm runs the check |
| `TestBookingRefusals` | `FacilityBookingTest` | inactive, outside, event not open, session |
| `TestChangedPriceAndChargeByHand` | `FacilityBookingTest` | 1200.00 logged, null price |
| `TestPrivateBookings` | `PrivateFacilityBookingTest` | 700.00 once, refusals, quote breakdown |
| `TestStayFacilityBookingChargeToAndScheduledRow` | `ReservationFacilityBookingTest` | Default routed folio, foreign folio refused, scheduled rows, stay cancel cleanup |
| `TestPostNowAndReplay` | `PostFacilityChargesTest` | 500.00 + 40.00, description, replay refused |
| `TestNightAuditPostsFacilityCharges` | `PostFacilityChargesTest` | Today posts, Tentative exception, catch-up date |
| `TestPostedBookingLocksAndCancelReverses` | `PostFacilityChargesTest` | Notes only, -500.00 reversal, closed folio refused |
| `TestEventLifecycleAndPayerUpdate` | `EventActionsTest` | Number, folio, confirm, cancel, complete on close, reopen |
| `TestEventFolioChargesReplayAndPayments` | `EventActionsTest` | Advance, Settlement, security deposit refused, foreign-only tax |
| `TestEventCompanySettlesToCityLedgerAndFinanceReports` | `EventActionsTest` | City ledger settlement, finance reports include event folios |
| `TestEventRoutesScopePermissionsAndFeatureFlag` | `EventPagesTest` | 404 off feature, 404 cross-property, 403 permission |
| `TestFacilityBookingsReportSectionsAndFilters` | `FacilityBookingsReportTest` | Sections, subtotal, statuses, crew header |
| `TestFacilityCalendarSection` | `FacilityTimelineTest` | Peak Confirmed per day, Tentative count |
| `TestActivityRunSheetAndCrewAssignment`, `TestGuidesAndBoats*` | `ActivityCrewTest`, `ActivitySessionTest` | Rows, no-change pick, Not set deletes, crew-in-use refusals |

## Open questions

None. Deferred items are listed in [features.md](../features.md).
