# Settings archives

**Scope:** Core

**Status:** Done

## Source in Estatell

- Docs `docs/soft-delete.md`, `docs/24-transportation/03-routes.md`, `05-vehicles-crew.md`, and `docs/33-facilities/02-facility-settings.md`, `06-guides-and-boats.md`.
- Tests `tests/Feature/Transportation/TransportRouteSettingsTest.php`, `TransportSettingsTest.php`, and `tests/Feature/Facilities/FacilitySettingsTest.php`, `ActivityCrewTest.php`.

## What changes for short-term rentals

Roommah also archives transport vehicles and facilities. Activity guides and boats already have equivalent soft-delete rules. Session presets may be removed because bookings store their times without a reference to the preset.

## Behaviour

Staff with `settings.manage` can archive unused settings items from their catalogues. Archived items leave settings lists and new pickers. Existing trips, activity bookings and reports retain the original references and names.

## Rules and data

- An enabled departure or a trip on an open stay blocks route archive. A non-cancelled dispatch run from the current date onward blocks a vehicle or crew archive. Clear unused defaults without changing historical runs.
- A non-cancelled facility booking from the current date onward blocks archive. Also turn off its linked charge item. Preserve bookings, the charge item and all posted lines.
- Archive writes are property-scoped and logged. Archive timestamps allow catalogue names to be reused where another catalogue does not reserve the name.

## Pages and routes

Archive actions are under Transportation, Facilities and Activities settings.

## Tests

| Roommah test | Estatell test |
| --- | --- |
| `TestTransportRouteArchiveRefusesOpenTripsAndKeepsHistory`, `TestTransportFleetArchiveRejectsUpcomingRunsAndRetainsPastManifest` | `TransportRouteSettingsTest.php` and `TransportSettingsTest.php` |
| `TestFacilityArchiveKeepsBookedHistoryAndTurnsOffChargeItem` | `FacilitySettingsTest.php` and `ActivityCrewTest.php` |
