# Transportation and boats

**Scope:** Section 24 of [features.md](../features.md) and the boat and transfer manifests of section 22.

**Status:** Implemented. See decisions 116–120. The numbers can be renumbered at merge.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/24-transportation/01-overview.md` to `10-manifests.md`
- Code (read for behaviour only): `app/Actions/Transportation/`, `app/Actions/Boats/`, `app/Actions/Transfers/`, `app/Services/Boats/`, `app/Services/Transportation/`, `app/Services/Reports/BoatManifest.php`, `app/Services/Transfers/TransferRunSheet.php`
- Tests (the expected results): `tests/Feature/Boats/BoatTripFareTest.php`, `BoatTripTest.php`, `BoatSailingsTest.php`, `BoatJobsTest.php`, `BoatBoardTest.php`, `BoatManifestReportTest.php`, `BoatDepartureTest.php`; `tests/Feature/Transfers/UnitTransferTest.php`, `TransferRunTest.php`, `VanJobsTest.php`, `TransferManifestTest.php`; `tests/Feature/Transportation/TransportSettingsTest.php`, `TransportRouteSettingsTest.php`, `TransportFareTest.php`, `TransportTabTest.php`

## What changes for short-term rentals

| Estatell | Roommah | Why |
| --- | --- | --- |
| One Pennant flag `Transportation` whose value lists the modes | Two plain flags, `boats` and `land-transfers` | Roommah flags are on/off only ([features.go](../../features/features.go)). Settings and the Transport page need either flag |
| A boat leg copies its time onto the unit's `arrival_time` / `departure_time` | No copy. A scheduled boat leg reads its time from its sailing (the run, else the departure). A charter, own-boat or road leg stores its own `time` | Roommah stays have no expected-time columns, and "store data once" forbids a copy. So `SetSailingUnitTimes` and the unit-time part of `UpdateBoatDeparture` are not needed |
| Leg date: the unit's arrival or departure date | The stay's `arrival_date` (In) or `departure_date` (Out) | Same rule. A stored `run_id` counts only while the run's date is the leg's date, so a date change needs no sync action |
| Fares: charge items in the Transport category | Same: a new `transport` transaction category. Per guest = `per_guest`, once per trip = `per_item` | Child prices and taxes stay on the existing charge item pages (the fare's **More settings** link) |
| Activities keep their own boats | Facilities (section 33) may later point at `transport_vehicles` (mode `boat`) | The vehicle table is generic: mode, name, registration, seats, active. It has no transport-only columns |

Decision 120 in [decisions.md](../decisions.md) tracks the follow-up work: the booking-form and company-portal leg pickers, Add unit leg copy, the Set boats Dialog, the Boat schedules tab and the departure Meals column, the Vans board tab, type-or-create pickers, Excel export and saved manifest columns, the dashboard "No boat" row, and the Boat column on the arrivals and departures lists.

## Behaviour

### Settings › Transportation (`settings.manage`, either flag)

- **Routes** list every route of the modes that are on. Add or edit: mode (set once), name, place ("Pick-up and drop-off at"), minutes, seats, per person fare, private fare, default vehicle. A name is unique per property and mode. A route is two-way. Routes are turned off, never deleted.
- **Route page** shows the details and, for a boat route, its **Schedule**: departures per direction sorted by leave time. A departure has direction, leaves, arrives, pick-up point, seats, fare, default boat, person in charge and assistants. Empty seats, fare and boat mean "the route's". A departure can be deleted only while no leg and no run uses it. Its direction cannot change while a leg uses it.
- **Fares** list the Transport charge items charged per guest or per item. Add or edit: name, code, charged (per guest or once per trip), price. A fare used by an available route or departure cannot be turned off.
- **Vehicles**: mode (set once), name, registration, seats, available. **Crew**: name, phone, works for (empty is own staff), available. One list each for both modes.

### Legs (Transport page of a stay)

`GET /p/{code}/stays/{stay}/transport` lists Boat in, Boat out, Transfer in, Transfer out for the modes that are on (no boat rows on day use). Users with `reservations.manage` set or clear each leg.

`transport.SetLeg` locks the stay and, in one transaction:

1. Checks, in order: the mode is on (`mode_off`); the stay is open (In while Confirmed, Out while Confirmed or Checked in) (`stay_not_open`); a boat leg is not on day use (`day_use`); the charge type is one of the mode's (`charge_type`); a scheduled boat names an available departure of the direction (`departure_not_found`) that is not cancelled on the date (`departure_cancelled`); a road leg or a picked charter route is available and of the mode (`route_not_found`); a charter, own boat or road leg has a time (`time_required`).
2. Writes the leg. A change of departure, sailing or charge type clears the tick and the run. A scheduled leg sent without a note keeps its note.
3. Syncs the charge when the charge type, route or departure changed.
4. Logs `reservation.transport_leg_set` ("Boat in: Scheduled boat 09:00 (Kuala Besut jetty)." or "Transfer in: Shared, Airport to hotel at 10:30.").

`transport.ClearLeg` removes the leg and its unposted charge rows, removes an emptied van run and logs `reservation.transport_leg_cleared`.

### Charge

- Fare: scheduled boat takes the departure's fare, else the route's per person fare. Charter and private road take the route's private fare. Shared road takes the route's per person fare. Included and own boat add nothing.
- The charge is an undated stay add-on (`stay_add_ons`), added through the ledger's add-on rules and linked in `stay_transport_leg_add_ons`. It posts at check-in with the add-on idempotency key `addon:{id}`. An Out leg set on a checked-in stay takes the business date and posts in that night's audit.
- **Package skip:** no charge when the stay's rate plan includes the same charge item. **Own add-on skip:** no charge when the stay already has the item as its own add-on.
- **Posted rows are never edited or deleted.** A change keeps a posted row and its link and warns "The old charge is already posted. Reverse it on the folio if needed."
- A refused charge (fare off) refuses the leg (`charge_not_found`), so a leg never goes without its charge.
- A party change rewrites the unposted per person charges (`transport.ChangeStayParty` wraps `ledger.ChangeStayParty`).

### Runs and the Boat Trips board (`boats`, `reservations.view`)

- A departure with no stored run on a date runs as its **main sailing**, built in memory with the departure's default boat and crew. The first change on a date stores it first.
- Staff change a sailing's boat, crew and times; add another boat to a departure; remove an added boat or an extra trip with no guests; reset a departure's date to the timetable (refused while an added boat or extra trip has guests); cancel a departure on a date or undo it (refused while it has guests); add an extra trip; add, change, tick or delete a boat job (Diesel, Linen, Supplies, Staff, Maintenance, Other; Other needs a note). Changes before the business date are refused (`date_closed`), except ticks and notes.
- **Move guests** moves boat legs to another sailing of the same date and direction. To another boat of the same departure or an extra trip it sets `run_id` and keeps the fare; to another departure it runs `SetLeg`, so the fare changes.
- Groups: sailings in time order, then Charter, Own boat, Boat jobs, then **Boat not set** (open stays arriving or leaving on the date with no boat leg).
- **Seats:** a sailing's limit is its boat's seats, else the departure's (or the route's); an extra trip with no boat has none. Every guest takes a seat. Seats never refuse.

### Transfers page (`land-transfers`, `reservations.view`)

- Road legs of Confirmed, Checked-in and Checked-out stays on the date, grouped by van run in pick-up order, then **Van jobs**, then **No van yet**.
- **Put on a van:** staff pick legs, one vehicle, one driver and an optional new pick-up time. Each leg moves to the run of its date, direction, time, vehicle and driver; a run is added when there is none and removed when its last leg leaves.
- Ticks (Arrived or Left) and notes work as on the boat board. A tick records who and when, never checks anyone in or out.

### Manifests

- **Boat Manifest** (`POST /boats/manifest`, CSV or PDF): one section per sailing ("Boat in · 09:00 Kuala Besut jetty → 09:45 · MV Sand Bay 1 · Awang (in charge), Daus"), then Charter, Own boat, Boat jobs and Boat not set. Columns: Departure, Room, Lead guest, Booking source, Phone, Adults, Children, Total, Boat, Crew, Tick, Reservation, Note. Each sailing ends in a seats line ("14 / 20 seats"). Lead guest only, never identity numbers.
- **Transfer Manifest** (`POST /transfers/manifest`, CSV or PDF): one section per vehicle and driver, then "Vehicle and driver not set". Columns: Pick-up, Direction, Route, Place, Room, Lead guest, Phone, Pax, Bags, Flight, Type, Vehicle, Driver, Reservation no., Note.
- The browser sends the date, the tab and optional leg ids. The server reads the rows again, so an id of another property is dropped. Both use `reservations.view`. Road manifests and the road board show the lead guest and phone only with `guests.view`.

## Rules

| Rule | Numbers |
| --- | --- |
| Scheduled boat fare with child price | Speedboat 35.00 per guest, Child 4–11 at 50 %. Stay of 2 adults and a child of 6: adult row qty 2 × 35.00, child row qty 1 × 17.50 |
| Change of departure replaces unposted rows | Ferry 20.00 per guest, no child price: one row qty 3 × 20.00. Old rows deleted, links on the same leg |
| Posted row is kept | Posted Speedboat row stays, new Ferry row added, 2 links on the leg |
| Out leg after check-in | Business date 2026-10-10: every fare row gets service date 2026-10-10 |
| Shared road | Airport van 40.00 per guest, 2 adults + 1 child, no child price: qty 3 × 40.00 |
| Private road | Private car 150.00 once per trip: qty 1 × 150.00 |
| Included / own boat / no fare | No rows, no links |
| Package skip | Rate plan inclusion of the fare: leg saved, no rows |

## Data

Property-scoped tables use `(property_id, id)` foreign keys. Leg-to-add-on links use `stay_id` to keep both sides on the same stay. Times of day are `varchar(5)` `HH:MM` with a check, as `meal_periods`.

```
transport_vehicles   id, property_id, mode (boat|road), name ≤ 60, registration ≤ 30, seats > 0, active
                     unique (property_id, mode, lower(name))
transport_crew       id, property_id, name ≤ 60, phone ≤ 30, works_for ≤ 60, active
                     unique (property_id, lower(name))
transport_routes     id, property_id, mode, name ≤ 60, place ≤ 120, minutes, seats,
                     per_person_charge_item_id, private_charge_item_id, default_vehicle_id, active
                     unique (property_id, mode, lower(name))
transport_departures id, property_id, route_id, direction (in|out), leaves_at, arrives_at, pickup_point ≤ 150,
                     seats, charge_item_id, default_vehicle_id, active
                     unique (route_id, direction, leaves_at); check arrives_at > leaves_at
transport_departure_crew  property_id, departure_id, crew_id, in_charge; one in charge per departure
transport_runs       id, property_id, mode, date, kind (guests|job), direction, departure_id, leaves_at, arrives_at,
                     pickup_point, vehicle_id, job_type, note ≤ 500, cancelled_at/by, done_at/by
                     checks as Estatell's data model (guests ⇔ direction, job ⇔ job_type, done only on jobs)
transport_run_crew   property_id, run_id, crew_id, in_charge; one in charge per run
stay_transport_legs  id, property_id, stay_id, mode, direction, charge_type (per_person|private|included|own),
                     route_id, departure_id, run_id (set null on delete), time, flight_number ≤ 10, bags 0–99,
                     note ≤ 255, ticked_at, ticked_by
                     unique (stay_id, mode, direction); shape checks by mode
stay_transport_leg_add_ons  stay_id, leg_id, stay_add_on_id (unique, cascade with the add-on)
```

- Money stays on `charge_items` and `stay_add_ons` (`numeric`). Nothing stores a fare amount or a total.
- Transport sits in action layer 3 and posts through the ledger’s add-on action with its idempotency key. Linked fare descriptions include the trip direction. Timetable changes and assignments serialize per property and mode.
- Enums with labels and options: `models.TransportMode`, `TransportDirection`, `TransportChargeType`, `RunKind`, `RunJobType`.

## Pages and routes

| Route | Page / action | Permission |
| --- | --- | --- |
| `GET /p/{code}/settings/transportation[/routes]`, `POST …/routes` | `Settings/Transportation` (tab routes) | `settings.manage` |
| `GET, PUT …/routes/{route}` | `Settings/TransportRoute` | `settings.manage` |
| `POST …/routes/{route}/departures`, `PUT, DELETE …/departures/{departure}` | departures | `settings.manage` |
| `GET, POST …/settings/transportation/{fares,vehicles,crew}`, `PUT …/{id}` | `Settings/Transportation` tabs | `settings.manage` |
| `GET /p/{code}/stays/{stay}/transport` | `Stays/Transport` | `reservations.view` |
| `PUT, DELETE /p/{code}/stays/{stay}/transport/{mode}/{direction}` | set or clear a leg | `reservations.manage` |
| `GET /p/{code}/boats` | `Operations/Boats` | `reservations.view` |
| `POST, PUT /p/{code}/boats/sailings`, `DELETE …/sailings/{run}` | sailings | `reservations.manage` |
| `POST /p/{code}/boats/departures/{departure}/reset`, `PUT …/cancellation` | reset, cancel or undo | `reservations.manage` |
| `POST /p/{code}/boats/trips/move` | move guests | `reservations.manage` |
| `GET /p/{code}/transfers` | `Operations/Transfers` | `reservations.view` |
| `PUT /p/{code}/transfers/run` | put on a van | `reservations.manage` |
| `POST /p/{code}/transport/jobs`, `PUT, DELETE …/jobs/{run}`, `PUT …/jobs/{run}/done` | boat and van jobs | `reservations.manage` |
| `PUT /p/{code}/transport/legs/{leg}/tick`, `PUT …/{leg}/note` | tick and note | `reservations.manage` |
| `POST /p/{code}/boats/manifest`, `POST /p/{code}/transfers/manifest` | CSV or PDF | `reservations.view` |

A row of another property, a run of the wrong mode, and a route of a flag that is off are a `404`.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestTransportSettingsNeedFlagAndScope`, `TestTransportViewerCanDownloadAndCannotManage` | `TransportSettingsTest.php` | Flags, permission, cross-property 404 |
| `TestTransportRoutesAndFaresRejectUnavailableSettings` | `TransportRouteSettingsTest.php`, `BoatDepartureTest.php`, `TransportFareTest.php` | Unique names, departure rules, delete refusals and fare safety across settings |
| `TestScheduledBoatFareSplitsByAgeAndChangesDeparture` | `BoatTripFareTest.php` | 2 × 35.00 + 1 × 17.50, then 3 × 20.00 on the same leg |
| `TestPostedFareIsKeptAndCheckedInOutFareTakesBusinessDate` | `BoatTripFareTest.php` | Posted rows kept, reversal is a separate line and the new 3 × 20.00 row posts once on 2026-10-10 |
| `TestNoFareCharterOwnAndPackageAddNothing`, `TestAnExistingManualAddOnDoesNotChargeTheSameFareAgain` | `BoatTripFareTest.php` | No duplicate or no-fare charges |
| `TestRoadLegChargesAndCancellation` | `UnitTransferTest.php`, `BoatTripFareTest.php` | 3 × 40.00, private 1 × 150.00, included removes charges, cancellation removes unposted rows and links |
| `TestBoatPartyChangeRepricesOnlyTheLinkedUnpostedFare` | `BoatTripFareTest.php` | Per-guest fares follow party changes |
| `TestBoatBoardSailingsAndManifest` | `BoatSailingsTest.php`, `BoatBoardTest.php`, `BoatManifestReportTest.php` | Main sailing, add boat, cancel, reset, move, CSV and PDF |
| `TestBoatAndVanJobs` | `BoatJobsTest.php`, `VanJobsTest.php` | Jobs, done and note required |
| `TestTransfersPutOnVanAndManifest` | `TransferRunTest.php`, `TransferManifestTest.php` | Van reuse and cleanup, manifest grouping and cross-property IDs dropped |

## Open questions

None. Deferred parts are listed above and in [decisions.md](../decisions.md).
