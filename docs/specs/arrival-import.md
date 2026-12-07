# Arrival import

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/12-reservations/13-arrival-import.md`, `12-past-and-migrated-stays.md`, `docs/17-onboarding/07-migration.md`
- Code `app/Services/Reservations/ArrivalImportReader.php`, `ArrivalImportPlanner.php` and `app/Actions/Reservations/ImportArrivals.php`
- Tests `tests/Feature/Reservations/ImportArrivalsTest.php`

## What changes for short-term rentals

Map rooms to Roommah units and existing plans. Boat departures remain with transportation. Import one row per unit.

## Behaviour

Staff upload an eZee Arrival List CSV or fill the Roommah CSV or XLSX template. Preview validates each row without inserting records. Staff confirm with a reason. The server reparses the file and imports the batch in one transaction.

## Rules

- Limit uploads to 300 rows and 2 MB. Accept case-insensitive headers, ISO and day/month/year dates, and valid nonnegative cent amounts. eZee's rate multiplied by its number of nights is the stay total.
- Group references with numeric suffixes and the same booking outcome. Keep assigned units and leave a booking without a specified unit unassigned when the type has capacity. Resolve names and configuration within the property.
- Skip cancelled, released, void and no-show rows. Preserve holds as confirmed with a note. An existing group external reference is already imported and is skipped. Validation failures roll back the batch.
- A past stay requires a known unit and an arrival on or after the first business date. Its historical nights use their actual service date and the current open posting date. Record old-system deposits only inside the migration window.

## Data

Use group external references, existing scoped stay and guest records, per-night rate overrides and immutable charges. Store the configured migration-window days in property settings.

## Pages and routes

Add import, preview and CSV/XLSX template routes under `/p/{code}/stays`. Require reservation and manual folio permissions. Show row outcomes and problems before enabling confirmation.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestArrivalImportPreviewAndReplay` | `ImportArrivalsTest.php` | eZee preview, group import and repeated upload |
| `TestArrivalImportRefusalRollsBackBatch` | `ImportArrivalsTest.php` | Bad row and availability refusals leave no partial groups |

## Open questions

None.
