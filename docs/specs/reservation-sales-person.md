# Reservation sales person

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/12-reservations/12-sales-person.md`, `docs/22-reports/01-core-reports.md` and `docs/22-reports/02-guest-list-and-daily-report.md`
- Code `app/Actions/Reservations/UpdateReservationSalesPerson.php` and `app/Services/Reservations/SalesPeople.php`
- Tests `tests/Feature/Reservations/UpdateReservationSalesPersonTest.php` and `CreateReservationTest.php`

## What changes for short-term rentals

Store the selection on a stay and reuse Roommah's active property memberships, including staff given access through a group. The picker describes the staff member who sold the stay.

## Behaviour

Staff with `reservations.manage` may select a sales person on booking creation, or set or clear one from the stay page. The picker lists active staff in the current property. The stay page displays the current selection even if that staff member is no longer active.

Booking performance can group by sales person. Arrivals can include their name as an optional column. Unassigned sales appear in No sales person. Guest-facing booking and channel paths omit this classification.

## Rules

- New assignments require an active staff login and active property membership. The employee's home property does not matter when their membership here is active.
- A same-value save is a no-op, including an existing inactive assignment. Changing the selection on completed or cancelled stays affects metadata and audit history. It does not reprice stays or change closed daily statistics.
- Log the assignment changes with scoped stay and staff IDs. Staff views receive names and IDs for this picker.

## Data

`stays.sales_person_id` is an optional reference to `users.id`, cleared if the user is deleted. Membership validation scopes the user to the current property. The migration does not assign anyone to existing bookings.

## Pages and routes

Use the existing `Stays/Create` and `Stays/Show` pages. `PUT /p/{code}/stays/{stay}/sales-person` changes the selection. The report option carries through print and exports.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestStaySalesPersonAssignment` | `UpdateReservationSalesPersonTest.php` | Active membership, closed stay, clear, deactivated record, wrong property and permission |
| `TestSalesPersonReportDimensions` | Arrivals and booking performance docs | Optional arrival column and breakdown with the unassigned group |

## Open questions

None.
