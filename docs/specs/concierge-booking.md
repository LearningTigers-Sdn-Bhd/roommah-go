# Concierge walk-in booking and quotes

**Scope:** [Concierge](../features.md)

## Source in Estatell

- `docs/30-concierge/01-overview.md`, Walk-in and Quote links
- `docs/35-ai-assistant/03-places-and-routes.md`, Quote links
- `app/Actions/Concierge/BookConciergeWalkIn.php`, `ConfirmConciergeWalkIn.php`, `CreateConciergeQuote.php`, and `ConfirmConciergeQuote.php`
- `tests/Feature/Concierge/ConciergeWalkInTest.php` and `ConciergeQuoteTest.php`

## Behaviour

- A property can enable walk-ins in Concierge settings. The lobby links to same-business-date inventory. Search accepts 1 to 8 adults and 1 to 14 nights. Eligible clean day-use inventory also offers hourly blocks.
- Offer the lowest eligible public desk rate for each available unit type. The server reprices under the inventory lock before creating a named stay and folio. Searching and viewing the details form create no booking.
- Permit at most ten pending walk-in holds per property and six submissions per ten minutes per address. Unpaid stays which require payment hold the unit for ten minutes. A zero-shortfall stay is confirmed and announced immediately. A paid hold is announced once using the existing booking email, notification and webhook.
- Use the signed stay page and Curlec for required taxes and the configured security deposit. Quote checkout charges the full stay including taxes and the deposit. The guest supplies their own details for a walk-in; an unverified email or phone never discloses a stored profile (the staff stay page instead links to compare and merge when a stored profile strongly matches).
- Keep the existing 24-hour AI quote and browser-bound checkout. The link is scoped to one property's quote. Checkout secrets and stay access are never available to a different browser holding only the quote URL.
- Tests use Estatell's RM100 per night, RM60 for two day-use hours and RM80 for three, and RM260 plus RM20.80 collected tax plus RM100 deposit for quote payment.
