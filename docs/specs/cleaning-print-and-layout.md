# Cleaning print and layout

**Scope:** Port

**Status:** Done

## Source in Estatell

- Docs `docs/19-housekeeping/01-room-status-board.md` and `02-print-and-layout.md`.
- Tests `tests/Browser/Docs/Housekeeping/PrintTheBoardTest.php` and `tests/Feature/Housekeeping/HousekeepingBoardTest.php`.

## What changes for short-term rentals

Exports use Roommah turnover tasks and the existing report download formats. Dorm-bed controls remain on the board.

## Behaviour

Managers with `settings.manage` save the property column order, visibility and PDF orientation. Staff with `cleaning.view` can select rows and export those rows, or export the current view when nothing is selected.

## Rules and data

The export rebuilds the board for the current business date and intersects selected task IDs with the same property-scoped rows. The layout stores typed column keys in order. Unit and status stay visible. The PDF uses the property letterhead.

## Pages and routes

The Cleaning board includes column controls, row selection and PDF/CSV export. Its layout and export routes sit under `/p/{code}/cleaning`.

## Tests

| Roommah test | Estatell test |
| --- | --- |
| `TestCleaningExportUsesSavedColumnsAndSelectedPropertyTasks` (layout) | `PrintTheBoardTest.php`, columns sheet |
| `TestCleaningExportUsesSavedColumnsAndSelectedPropertyTasks` (export) | `PrintTheBoardTest.php`, ticked rooms and one housekeeper sheet |
