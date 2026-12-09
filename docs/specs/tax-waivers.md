# Tax waivers and line tax edits

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/06-catalogues/03-taxes.md#tax-waivers`, `docs/13-folio/07-move-charges.md#collected-taxes`, `docs/13-folio/08-manual-folio.md#row-menu-on-posted-lines`
- Code `app/Actions/Folio/WaiveUnitTax.php`, `RemoveUnitTaxWaiver.php`, `WaiveGroupTax.php`, `AddLineTax.php`, `RemoveLineTax.php`, `MoveCollectedTaxes.php`, `UndoCollectedTaxMove.php`, `app/Services/Catalogues/TaxWaivers.php`, `app/Services/Folio/CollectedTaxPayer.php`, `MovedCollectedTaxes.php`
- Tests `tests/Feature/Folio/WaiveUnitTaxTest.php`, `WaiveGroupTaxTest.php`, `CollectedTaxPayerTest.php`

## Behaviour

- **Waive a tax for a stay:** staff choose waivable taxes, a reason and a reference. The reason is either "paid to someone else" (staff name the payer) or "guest has a receipt". Live tax lines already posted on the stay's nights are reversed on the business date. Nights not posted yet, night price fixes, and the Scheduled rows leave the tax off. Add-ons and fees keep their tax.
- **Charge again:** removing the waiver brings the tax back for nights not posted yet. Lines reversed by the waiver stay reversed. To tax a posted night again, staff use Add tax.
- **Group waiver:** waives the chosen taxes for several stays of one reservation. Each stay gets only the taxes it has not waived yet and that apply to its guest. A stay with none left is skipped.
- **Add tax:** posts enabled, non-inclusive taxes under a posted charge, worked out on its net amount. The charge stays as it is.
- **Remove tax:** reverses one tax line of a posted charge. The charge and its other taxes stay.
- **Collected-tax routing & moves:** when a room night posts to a company-paid folio (not the stay's own unit folio) and the company does not pay collected taxes (controlled by `stay_groups.collected_taxes_payer`, falling back to `companies.pays_collected_taxes`), any `collect_at_check_in` tax posts on the stay's unit folio as a child of the room charge. Staff with `folio.transfer` can move those posted taxes back under their room lines on the target folio (and only to their room line's folio) in one transfer group.
- **Undo a collected-tax move:** staff with `folio.transfer` can undo any moved collected tax; every live tax of that transfer group on that folio is reversed and re-posted on its original guest folio under the same room line, ready to be moved again if needed.
- **Foreign-only taxes by guest nationality:** a foreign-only tax applies only when the stay's guest nationality is known and differs from the property's country code (`IsForeignNationality`). Stays created from an online booking hold keep the hold's `foreign_guest` answer; every other stay (staff-created, company portal, channel, kiosk) checks the primary guest's `nationality_code` (falling back to `stays.guest_id`). Check-in and ledger charge postings refuse with `ErrNationalityRequired` when an enabled foreign-only tax applies and the guest has no known nationality. Changing the primary guest on a checked-out stay never edits posted folio lines; if the foreign status differs and enabled foreign-only taxes exist, the action returns a warning so staff can correct the folio with reversal lines.

## Rules

- A waiver needs a confirmed, checked-in or checked-out stay, a tax with `can_be_waived`, and a tax that applies to the guest. A foreign-only tax for a domestic guest is refused.
- A tax already waived is refused, which also stops a double click. Every check runs before the first write.
- The folios holding the reversed lines must be open, and the business date must be open.
- Line tax edits refuse a reversed, reversal or child line, a charge with a live discount, a tax already on the line, and an inclusive tax.
- Add tax keys are `tax-add:{form key}:{tax id}`. Sending the same form key again writes nothing.
- Permissions: `folio.waive-tax` (owner, manager, operations, finance) for waivers. `folio.manual` for line tax edits.

## Data

- `stay_tax_waivers (property_id, stay_id, tax_id, reason, paid_to, reference, user_id)`, unique per stay and tax. A check makes `paid_to` required exactly when the reason is `paid_elsewhere`. Waivers are settings for future nights: removing one deletes the row. The ledger keeps its reversals.
- `companies.pays_collected_taxes` (default `false`), `stay_groups.collected_taxes_payer` (`guest` | `company` | `null`), and `folio_lines.transfer_group_id` (indexed).

## Pages and routes

| Route | Handler |
| --- | --- |
| `POST /p/{code}/stays/{stay}/tax-waivers` | `staytaxwaivers.Store` |
| `DELETE /p/{code}/stays/{stay}/tax-waivers/{tax}` | `staytaxwaivers.Destroy` |
| `POST /p/{code}/stay-groups/{group}/tax-waivers` | `grouptaxwaivers.Store` |
| `POST /p/{code}/stays/{stay}/folio-lines/{line}/taxes` | `linetaxes.Store` |
| `DELETE /p/{code}/stays/{stay}/folio-lines/{line}/taxes/{tax}` | `linetaxes.Destroy` |
| `POST /p/{code}/stay-groups/{group}/folio-moves` | `foliomoves.Store` (moves collected taxes to their room line's folio) |
| `POST /p/{code}/stay-groups/{group}/folios/{folio}/lines/{line}/tax-move/undo` | `taxmoveundos.Store` |

The stay folio shows a **Taxes paid elsewhere** card, plus **Add tax** and **Remove tax** in the row actions. The group folios page lists movable collected taxes and offers **Undo tax move** on moved collected taxes.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestStayTaxWaiverReversesPostedNightTaxAndSkipsFutureNights` | `WaiveUnitTaxTest.php` | RM300 night with 8% tax: the waiver reverses 24.00. A missing payer and a second waiver are refused. Removing the waiver brings the tax back for future nights, and the reversal stays |
| `TestTaxThatCannotBeWaivedIsRefused` | `WaiveUnitTaxTest.php` | A tax without `can_be_waived` is refused and nothing is saved |
| `TestGroupTaxWaiverCoversEveryChosenStay` | `WaiveGroupTaxTest.php` | Two stays get a waiver each. A repeat is refused |
| `TestLineTaxRemoveAndAddBack` | — | Remove 8.00 tax, add it back with a form key, replay writes nothing, a second add is refused. Balance 108.00 |
| `TestCollectedTaxRoutesToGuestAndMovesToRoomFolio` | `CollectedTaxPayerTest.php` | 2 nights × RM300 + RM10 tourism tax: master 600.00, guest 20.00; refuses wrong target; moves to master 620.00 / guest 0.00; repeat refused; reversing one room night drops master to 310.00 |
| `TestUndoCollectedTaxMoveRestoresGuestFolioAndRefusesRegularTax` | `CollectedTaxPayerTest.php` | Undo move returns both taxes (master 600.00, guest 20.00), second undo refused, restored taxes can move again (master 620.00) |
| `TestCompanyPayingCollectedTaxesKeepsTaxOnMasterAndRefusesUndo` | `CollectedTaxPayerTest.php` | Company with `pays_collected_taxes` keeps tax on master, creates no unit folio, and refuses undo |
| `TestForeignOnlyTaxSkipsDomesticAndChargesForeignOnStaffStay` | `TaxCalculatorTest.php` | RM100 night + RM10 flat foreign-only tourism tax: domestic (`my`) posts `100.00` (0 tax lines), foreign (`sg`) posts `110.00` (1 tax line) |
| `TestForeignOnlyTaxFollowsPropertyCountry` | `TaxCalculatorTest.php` | TH property: `th` guest exempt, `MY` guest charged |
| `TestUnknownNationalityRefusesPostingAndCheckInUntilSet` | `PostRoomChargesTest.php`, `FrontDeskStayTest.php` | Unknown nationality refuses night posting (0 lines, 0 folios) and check-in until nationality is set |
| `TestBookingHoldForeignGuestAnswerStillWinsOverGuestNationality` | — | Online booking hold `foreign_guest` overrides guest `nationality_code` in both directions |
| `TestForeignOnlyTaxWaiverRefusesDomesticAndAllowsUnknownOrForeign` | `WaiveUnitTaxTest.php` | Foreign-only waiver refused for domestic guest, allowed when nationality is unknown |
| `TestCheckedOutPrimaryGuestChangeWarnsWithoutMutatingLedger` | `AttachGuestTest.php` | Switching checked-out stay primary from `MY` to `SG` warns with tax names and writes 0 folio lines |

## Open questions

- Recalculate line tax is not ported. Staff remove and add taxes instead.
- The group waiver has a route but no form on the reservation billing page yet.
