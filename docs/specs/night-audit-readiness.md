# Night-audit readiness panel

**Scope:** Port

**Status:** Done

## Source in Estatell

- Docs `docs/20-night-audit/02-readiness-panel.md` and `03-audit-run.md`.
- Tests `tests/Feature/NightAudit/AuditReadinessTest.php`, `DismissAuditExceptionTest.php`, `tests/Feature/Folio/RetryRoomChargeTest.php`, and `tests/Feature/Packages/FixPackageNightPriceTest.php`.

## What changes for short-term rentals

Roommah uses the existing Night audit page and stay-level rows. Staff open the existing stay and folio pages for check-in, check-out and settlement.

## Behaviour

- Staff with `night-audit.run` and `reservations.manage` can auto-assign a unit or bed, mark an overdue arrival as no-show at the displayed policy fee, or extend an in-house overnight stay due today by one night.
- The readiness list shows unresolved earlier exceptions. Staff with `night-audit.run` can dismiss one with a reason. Retrying a room charge or repricing also needs `reservations.manage`.
- A carried inclusion failure on a package shows the existing Fix price preview and apply action. Correcting already-posted nights requires `reservations.change-price`.

## Rules and data

- Recheck the date and stay under lock before staff fixes. Assignment runs from the business date through the remaining nights. Use the current business date for postings and retain the original service date and nightly idempotency key. A successful retry or dismissal records the actor and resolves the exception. A refused retry rolls back.
- Package redistribution keeps the MYR 1,760.00 total. With one night already charged at 586.67, the other two become 946.67 and 226.66. If both later nights are charged, the whole-stay spread is 1,066.67, 346.67 and 346.66, with ledger reversals for corrected postings.

## Pages and routes

- The Night audit page posts `/night-audit/stays/{stay}/fixes`, `/night-audit/exceptions/{exception}/retry` and `/night-audit/exceptions/{exception}/dismiss` under the current property.
- The existing `fix-price` and `fix-price/preview` endpoints handle redistribution.

## Tests

| Roommah test | Estatell test |
| --- | --- |
| `TestReadinessAssignsMissingUnit`, `TestReadinessRepairsNoShowAndExtendsDueDeparture` | `AuditReadinessTest.php` |
| `TestReadinessRetriesAndDismissesCarriedExceptions` (retry) | `RetryRoomChargeTest.php` |
| `TestReadinessRetriesAndDismissesCarriedExceptions` (dismissal) | `DismissAuditExceptionTest.php` |
| `TestFixPackageNightPriceUnchargedRespread`, `TestFixPackageNightPriceWholeStayUsesReversalsAndRequiresPermission` | `FixPackageNightPriceTest.php` |
