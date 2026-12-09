# Cleaning flags and remarks

**Scope:** Port ([feature inventory](../features.md))

**Status:** Done

## Source in Estatell

- Docs `docs/19-housekeeping/01-room-status-board.md` and `04-dorm-beds.md`.
- Code `app/Actions/Housekeeping/SetDoNotDisturb.php`, `SetRoomPriority.php`, `SetNeedsMaintenance.php` and `SetRoomRemark.php`.
- Tests `tests/Feature/Housekeeping/HousekeepingBoardTest.php`.

## What changes for short-term rentals

Roommah keeps priority, maintenance and remarks on turnover tasks. Do not disturb applies to the unit, including dorm units, so staff can set it even when the unit has no turnover task.

## Behaviour

- Staff with `cleaning.update` can set or clear Do not disturb from the Cleaning board. Staff with `cleaning.view` can see flagged units and their turnover tasks.
- Staff with `cleaning.update` can save a remark and flag a task for maintenance. Staff with `cleaning.assign` can change priority and clear maintenance from the assignment form.

## Rules and data

- `units.do_not_disturb_on` stores the business date of the request. The board shows the flag only on that date. It is advisory and does not change the cleaning status or availability.
- A change records the staff member and unit in the activity log. Repeating the same request records no additional change.
- Unit writes are property scoped. An archived unit or a unit at another property returns 404.

## Pages and routes

The Cleaning board sets the flag with `POST /p/{code}/cleaning/units/{unit}/do-not-disturb` and clears it with `DELETE` on the same path.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestCleaningDoNotDisturbUsesTheBusinessDate` | `HousekeepingBoardTest.php`, priority and do-not-disturb are set for the board date and cleared | Set and clear for the business date, audit, and expire when the date advances |
| `TestCleaningDoNotDisturbScopesTheUnit` | `HousekeepingBoardTest.php`, a room of another property is not found | Auth, permission, and cross-property checks |
| `TestCleaningBlocksRemarksAndPermissionsIsolation` | `HousekeepingBoardTest.php`, task flags and remarks | Maintenance flag and remark, priority, permission to dismiss |
