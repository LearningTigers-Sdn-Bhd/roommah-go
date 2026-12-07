# Child prices

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/08-rates/01-rate-plans.md`, `docs/08-rates/03-pricing-strategies.md` and `docs/02-property/04-age-groups.md`
- Code `app/Actions/Rates/SaveRatePlanChildPrices.php`, `app/Http/Requests/Rates/RatePlanChildPricesRequest.php` and `app/Services/Rates/Pricing/PerGuestPricing.php`
- Tests `tests/Feature/Rates/RateQuoteServiceTest.php`, `DerivedRatePlanTest.php` and `tests/Browser/Docs/Pricing/RatePlans/ChildPricesTest.php`

## What changes for short-term rentals

Apply age-group prices to per-guest rates and the existing flat child charge to per-unit rates. Legacy stays and callers with a saved child count but no ages retain their count-based price path. New staff bookings collect one age per child. Guest-facing packages remain in their later phase.

## Behaviour

Staff configure each age group's pricing from a per-guest plan. New plans give the first group Free pricing and remaining groups 50% pricing. Adding a property age group assigns a Free price for it and flags per-guest plans for review. Saving every current group clears the flag. A derived plan uses its parent's age prices.

## Rules

- Free has no stored value. Percent uses the nightly one-adult occupancy amount, falling back to the adult rate. Fixed uses the saved amount per child. Round each child price to cents.
- Use a matching property age group. An age above the last configured group counts as an adult. A child above the infant band waives a lone adult's supplement. With one configured child group, that group waives the supplement. A child in the first of several bands does not waive it.
- With RM400 per adult, RM600 for two adults, and ages 2 and 8 at Free and 50%, the total is RM800. At RM100 per adult with fixed child pricing of RM35 and a RM30 single supplement, one adult and child aged 5 pay RM135, while two adults and the child pay RM235. With an adult rate of RM100.05, a 50% child price is RM50.03.
- A two-adult party paying RM100 per adult and RM40 for a six-year-old pays RM270 on a derived +RM10 per-guest plan, or RM120 on a −50% plan.
- Prices and ages belong to the current property. Reject stale age-group lists, missing age prices, and unavailable groups. Updating settings does not change already quoted nights.

## Data

`rate_plan_child_prices` references a rate plan and age group with a typed option and optional decimal value. `stay_child_ages` holds ages entered for each stay. Staff quotes and later quotes for new nights use the saved ages. Existing stays keep their snapshots.

## Pages and routes

`GET` and `PUT /p/{code}/rates/plans/{plan}/child-prices` show and update the current age groups on a per-guest plan. Add age inputs to the existing staff booking form.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestChildPriceQuoteExamples` | `RateQuoteServiceTest.php` | RM800 example, fixed pricing and supplement, rounding and older ages |
| `TestDerivedQuotesInheritChildPrices` | `DerivedRatePlanTest.php` | RM270 and RM120 from the parent's age prices |
| `TestChildPriceSettingsReview` | `ChildPricesTest.php` | Free default and review flag after adding a group, validated complete save |

## Open questions

None.
