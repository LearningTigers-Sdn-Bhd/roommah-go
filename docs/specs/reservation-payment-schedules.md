# Reservation payment schedules

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/15-city-ledger/06-agent-payment-schedule.md` and `docs/15-city-ledger/01-companies.md`
- Code `app/Actions/Reservations/SetReservationPaymentSchedule.php`, `UpdateReservationCompany.php` and `app/Services/Reservations/AgentPaymentSchedule.php`
- Tests `tests/Feature/CityLedger/AgentPaymentScheduleTest.php`

## What changes for short-term rentals

Bring company setup, property and company booking terms, and the reservation company link into Phase 5 with user approval. Company bulk operations, AR credit terms, invoices, credit control, and the company portal remain in Phase 6. The Phase 6 agent schedules and reminders feature row covers the portal and company follow-up flows.

## Behaviour

Staff set property defaults and may override them for a company that pays per booking. New desk bookings with a company and existing bookings linked to one receive payment deadlines. The reservation displays its payment stages.

## Rules

- Only companies paying per booking with schedules enabled qualify. Existing deadlines are retained after later terms changes. When the company's schedule is disabled or it is switched to direct billing, hide the stages.
- Use the property time zone and earliest arrival. The settings default to 50%, 72 hours, and 30 days. A 14 October 20:00 booking for 20 December is due on 17 October at 20:00 and 20 November at 23:59 local. For 3 November, charge the whole amount on 17 October. For arrival the next day cut the deposit deadline to check-in. If check-in already passed, allow at least 30 minutes from booking.
- Round the deposit up to the cent. The agent total and paid amount come from the folios the company pays and charges scheduled to those folios. RM1,000.00 at 50% gives RM500.00 on each stage. RM300.00 received leaves RM200.00 before the deposit is covered.
- Display Paid, Due or Overdue. Overdue never cancels a booking.

## Data

Store terms on property settings and optional overrides on companies. Store the effective deposit percent and deadlines once on the booking group header, including a single-unit booking with a company. Amounts come from current charges and signed ledger entries.

## Pages and routes

Property agent payment settings, a scoped company list and company forms, a company field on desk group and single bookings, and payment stages on the reservation. The routing slice assigns the company master folio and routes scheduled and posted charges.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestAgentPaymentScheduleDeadlines` | `AgentPaymentScheduleTest.php` | Exact deadlines, shorter stay, clipped hold, and 30-minute minimum |
| `TestAgentScheduleStagesOnGroupBooking` | `AgentPaymentScheduleTest.php` | Two RM500.00 stages and immutable deadlines |

## Open questions

None.
