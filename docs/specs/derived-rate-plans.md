# Derived rate plans

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/08-rates/04-derived-rate-plans.md` and `docs/08-rates/02-daily-rates-and-restrictions.md`
- Code `app/Actions/Rates/SaveRatePlanDerivation.php`, `CreateDerivedRatePlan.php` and `app/Services/Rates/DerivedRateResolver.php`
- Tests `tests/Feature/Rates/DerivedRatePlanTest.php`, `CreateDerivedRatePlanTest.php` and `RateCalendarTest.php`

## What changes for short-term rentals

Use Roommah's existing per-unit and per-guest strategies. Package, bed, day-use and company-access options apply when their modules are introduced. Existing booked nights keep their price snapshots.

## Behaviour

Staff with rate management permission can make a plan follow a different active plan in their property and preview the resulting price. A parent has the same pricing basis, covers all the follower's unit types and does not itself follow a plan. A parent with active followers cannot be archived or drop a unit type those followers sell. The follower retains its own restrictions and discounts. The calendar shows inherited prices as read-only.

## Rules

- Use decimal arithmetic per night. A percentage scales base, extras and single supplement separately before rounding each component to cents. A fixed adjustment applies to one unit or to the number of guests, based on the pricing basis. A decrease drains base, extras, then supplement, up to the night's total.
- RM200 becomes RM180 at −10%, RM250 at +RM50, RM180 at −RM20, and RM0 at −RM500. Changing a parent's price from RM200 to RM220 changes a −10% follower's quote from RM180 to RM198.
- For 2 adults at RM100 and 1 child at RM40, +RM10 per guest totals RM270. At −50%, the same party totals RM120. Child prices are supported by the next slice.
- Do not apply the parent's long-stay discounts. With two RM200 nights and a −RM50 adjustment, the total is RM300 even if the parent offers 50%. The follower's own 10% discount brings the total to RM270.
- Converting an existing standalone plan requires staff confirmation. Clear its daily and occupancy prices, including Roommah's default nightly rate. Keep its restriction rows. Stopping leaves the plan unpriced until staff set new prices.
- The rate calendar previously rejected JSON occupancy prices because the request binder accepts string map keys. The conversion regression covers writing those prices through HTTP and clearing them only on a confirmed conversion.

## Data

`rate_plans` holds the optional parent, typed adjustment and signed decimal value. Scope parent and child to the same property. Quote from the parent's live inputs. Leave existing ledger and stay-night data intact.

## Pages and routes

Use the current rate plan editor, calendar and booking quote paths. Conversion and preview use the owning rate plan's pricing subresource. Creating a new derived plan and converting an existing plan share the same eligibility and quotation rules.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestDerivedRateQuoteOnStaffBooking` | `DerivedRatePlanTest.php` | RM200 examples, live parent prices, and follower-only discounts |
| Derived plan settings tests | `DerivedRatePlanTest.php` and `CreateDerivedRatePlanTest.php` | Eligibility, configuration, guards and read-only calendar |

## Open questions

None.
