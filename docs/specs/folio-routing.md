# Folio routing

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/13-folio/03-routing.md`, `docs/12-reservations/02-group-bookings.md`
- Code `app/Services/Folio/FolioRouter.php`, `app/Actions/Folio/SyncRoutingRules.php`, `CreateRoutingRule.php`
- Tests `tests/Feature/Folio/FolioRoutingTest.php`, `FolioRoutingRuleRouteTest.php`, `tests/Feature/Reservations/UpdateReservationGroupTest.php`

## What changes for short-term rentals

Unit folios stay attached to Roommah's stays. Master and third-party folios attach to the booking header. City-ledger settlement and package inclusions follow their feature rows. The Phase 5 tax slice adds collected-tax overrides.

## Behaviour

The reservation billing mode creates the default master routing. Authorized staff create third-party folios and manage manual rules on the group billing screen. A rule determines the target of future postings. The group shows each folio and its posted balance.

## Rules

- Code beats category, then all charges. At each level a unit rule beats an all-unit rule. Follow one rule. Reject rules for a different reservation or property, duplicate selectors and manual rules to a closed target.
- Master pays sends room charges to the master, and Master pays all sends every charge there. Each pays has no default rule. A company always has a master, and other reservations need at least two live units. A cancellation leaves existing master rules in place.
- Tax and discount children follow their charge. A closed target refuses posting. The original posting key and reversal folio are retained after routing changes.
- Refuse a billing change while the master still holds payments. For the reference RM100.00 case, a name-only edit succeeds, a mode change fails, and a full refund allows the mode change.

## Data

`folio_routing_rules` links a scoped booking, optional unit and charge selector, and target folio. The database rejects duplicate selectors with nulls equal. Master and third-party folios use explicit booking and payer references. Existing charge lines and payments are immutable.

## Pages and routes

The group detail links to its billing view, with endpoints for third-party folios, master payments and manual routing rules. Show the saved instructions and each folio's posted lines.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestGroupBillingRoutesChargesAndKeepsPostedLines` | `FolioRoutingTest.php` | Master room charge and tax, separate extras and replay after change |
| `TestMasterPaymentBlocksBillingModeChange` | `UpdateReservationGroupTest.php` | RM100 held on master blocks changing billing |
| `TestManualRoutingRulesRejectForeignDuplicateAndBillingRules` | `FolioRoutingRuleRouteTest.php` | Duplicate selectors, tax category, unit or folio from another reservation, and removing a billing-mode rule are refused |

## Open questions

None.
