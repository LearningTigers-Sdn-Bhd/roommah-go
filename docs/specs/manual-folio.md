# Manual Folio Editor and Manual Batches

**Module:** Folio
**Status:** Built
**Estatell references:**
- Doc: `../estatell/estatell/docs/13-folio/08-manual-folio.md`
- Code: `../estatell/estatell/app/Actions/Folio/PostManualBatch.php`, `EditLine.php`, `RecalculateLineTax.php`
- Tests: `../estatell/estatell/tests/Feature/Folio/PostManualBatchTest.php`, `EditLineTest.php`, `ManualLineActionsTest.php`

## Rules

1. **Two dates on every folio line.** `posting_date` is always the property's current open business date (closed dates never change). `service_date` is the date the charge, payment or refund actually occurred and is enforced by a database CHECK constraint (`service_date <= posting_date`).
2. **Immutable manual batches.** Every manual batch, line edit, and tax recalculation writes an immutable `folio_manual_batches` row (`property_id`, `folio_id`, `reason`, `idempotency_key` unique, `user_id`, `created_at`) and links every written or reversed `folio_lines` row via `manual_batch_id`.
3. **Typed reason enum.** `ManualFolioReason` provides six ordered reasons (`paper_folio`, `missed_charge`, `missed_payment`, `old_system`, `fix_mistake`, `other`). When `other` is chosen, `reason_details` is required (up to 500 characters); otherwise the server records the reason's label.
4. **Atomic manual batches (`PostManualBatch`).** Locks all touched folios of the stay (or stay group) in ID order. Accepts 1 to 100 rows (`charge`, `payment`, `refund`).
   - Replays idempotently on `folio_manual_batches.idempotency_key` without writing duplicate lines or receipts.
   - Charges accept custom `service_date` (<= business date, >= property go-live/first business date) and optional `tax_ids` override. Charges on a Master or Third-party folio require a target `stay_id` (unit); Unit folios imply their own stay.
   - Payments accept `service_date` (dates before go-live allowed only for the `old_system` method) and `purpose` scoped by folio type (Unit: `settlement`, `advance`, `security_deposit`; Master: `settlement`, `advance`; Third party: `settlement` only).
   - Refunds target a completed refundable payment on one of the locked folios and keep the original payment's purpose.
   - Optional `close_folio` closes the managed folio inside the same transaction; any refusal (including non-zero balance or pending online refund) rolls back the entire batch, batch row and document sequence increments.
   - Logs `folio.manual_batch_posted` with `manual_batch_id`, `reason`, `lines`, and `closed`.
5. **Edit a posted charge (`EditFolioLine` & `PreviewEditFolioLine`).**
   - Allowed only on an Open folio for a live, top-level, non-night (`night:...` refused — use Change night price), non-discounted charge line.
   - Validates non-empty description (<= 120 chars), quantity 1..999, unit amount > 0 (<= 2 dp), enabled property taxes, and at least one field changed (`nothing_changed` otherwise).
   - Preview returns before/after net, tax, total, and difference without writing.
   - Execution reverses the line and its tax children and posts one replacement charge (`idempotency_key = edit:{line_id}`) preserving `charge_item_id`, `source_type`, `source_id`, `service_date`, and `migrated`, tagged with `manual_batch_id`. Logs `folio.line_edited`.
6. **Recalculate line tax (`RecalculateLineTax`).**
   - Allowed only on an Open folio for a live, top-level, non-discounted charge line.
   - Recomputes taxes from the charge item's current linked taxes and the guest's current nationality.
   - Refuses if the net amount would change (`net_amount_changed`) or if the resulting tax lines match the live tax lines (`tax_unchanged`).
   - Reverses only the current live tax children and writes fresh tax lines (`tax-recalc:{line_id}:{n}:tax:{tax_id}`) under the original charge, tagged with `manual_batch_id`. Logs `folio.line_tax_recalculated`.
7. **Permissions & scoping.** All endpoints require `folio.manual`, an active live property (`EnsurePropertyIsLive`), and property-scoped stay/folio/line lookup (`404` across properties or folios).

## Routes

- `GET /p/{code}/stays/{stay}/manual-folio` (`stays.manual-folio.show`)
- `POST /p/{code}/stays/{stay}/manual-folio` (`stays.manual-folio.store`)
- `POST /p/{code}/stays/{stay}/folio-lines/{line}/edit/preview` (`stays.folio-lines.edit.preview`)
- `POST /p/{code}/stays/{stay}/folio-lines/{line}/edit` (`stays.folio-lines.edit.store`)
- `POST /p/{code}/stays/{stay}/folio-lines/{line}/recalculate-tax` (`stays.folio-lines.recalculate-tax.store`)
