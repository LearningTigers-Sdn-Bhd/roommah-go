# Held payments and folio credit refunds

**Scope:** Port from [features.md](../features.md).
**Status:** Done.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/14-payments/01-payments-and-refunds.md`
- Code `app/Actions/Payments/RefundHeldPayment.php`, `RefundFolioCredit.php`

## Behaviour

- **Held payment refund:** `ledger.RefundPayment` already gives money back the way the payment's method allows. An online payment is asked of Curlec and posts when Curlec confirms. Any other posts a refund line at once.
- **Refund folio credit:** staff give back the credit of an open folio without a check-out. The amount is split across the payments the folio still holds: the newest first, because an overpayment is usually the latest, and security deposits last, because the guest is still in house.
- Online parts are reserved in the same transaction as the other parts and sent to Curlec after the commit, as a single online refund is.

- **Refund problem alert:** when Curlec refuses an online refund, at once or by webhook, staff with `payment.refund` get `online_refund_needs_attention` by mail and in-app, with a link to the folio. A timeout does not alert: the refund may still go through.

## Rules

- The amount is at most the credit (minus the folio balance) and at most what the payments still hold. Otherwise it is refused, naming both limits.
- Each part uses the key `{form key}:{payment id}`. Sending the form key again writes nothing.
- Any refusal rolls back every part. The folio and the business date must be open.
- A refund to another method needs `payment.refund-other-method` and a reason, and is refused for an online part.
- Permission: `payment.refund`. The property must be live.

## Tests

`tests/feature/ledger/folio_credit_refunds_test.go`. `curlec_refund_errors_test.go` checks the alert. The online part reuses the reservation and Curlec submit that `payments_refunds_and_curlec_test.go` covers.
