# Rate plan company access

**Scope** Core ([features.md](../features.md))

**Status** Done

## Source in Estatell

- Docs — `docs/08-rates/01-rate-plans.md#who-can-use-this-rate`, `docs/15-city-ledger/01-companies.md` (Rates tab), `docs/23-company-portal/01-company-portal.md` (rate visibility).
- Code — `app/Actions/Rates/SetRatePlanCompanyAccess.php`, `AddRatePlanCompanies.php`, `UpdateRatePlanCompany.php`, and `RemoveRatePlanCompany.php` in the same directory. The filters are in `app/Services/Rates/CompanyRateAccess.php`, `app/Services/Rates/CompanyRatePlans.php`, and `app/Services/Portal/PortalRatePlans.php`.
- Tests — `tests/Feature/Rates/RatePlanCompanyAccessTest.php`, `CompanyRatePlanTest.php`, and `CompanyMarketTest.php` in the same directory. Portal cases are in `tests/Feature/Portal/PortalOffersTest.php`.

## What changes for short-term rentals

Roommah rate plans are nightly. Decision 81 delivers rate access before its desk and portal booking integrations. The Rates tab shows the configured Portal flag. Portal login status comes with the portal task.

## Behaviour

Open **Companies** from an active rate plan. Staff with rate management permission can choose who may use the plan, set its market and pick where it is offered. For **Only these companies**, staff can set Front desk and Portal per company. Adding and removing links also requires `company.manage`. Staff with `company.view` can open **Company › Rates** to see the company's market, applicable company plans and where each is offered.

## Rules

| Access | Front desk | Portal |
| --- | --- | --- |
| Everyone | Every booking, including walk-ins | Hidden |
| All companies | Any selected company, if Front desk is on | Any company, if Portal is on |
| Only these companies | A linked company with Front desk on | A linked company with Portal on |

- Company-only plans must also match the company's market. A plan open to both markets includes companies with no market set.
- All companies and each selected company row require at least one channel. Additions require active companies at the same property and enable both channels. Re-adding a linked company preserves its settings. Staff can remove the last link.
- Switching access keeps links and restores their effect upon returning to Only these companies. Everyone clears the market and keeps the saved All companies switches. Archived plans keep links and cannot be edited. Suspended companies keep their configuration and cannot book.
- Existing bookings retain their plan and price. The filter returns eligibility by access, company and channel. Booking callers still handle availability, pricing and portal authentication.
- Public booking settings and offers only show Everyone plans. Public quotes and new holds refuse company-only plans even if their online toggle is on.
- Successful changes log activity. Retries that change nothing do not log a duplicate.

## Data

- `rate_plans` gains `company_access` (defaults to `everyone`), nullable `company_market` (`local` or `international`), and `company_at_desk` and `company_in_portal` (both default true). Check constraints enforce valid values and at least one channel for All companies.
- `company_rate_plans` stores `id`, `property_id`, `company_id`, `rate_plan_id`, `at_desk`, `in_portal`, `created_at`, and `updated_at`. The company and rate plan pair is unique. Composite foreign keys keep both records in the same property. Company deletion cascades to the link and the plan foreign key restricts deletion. At least one channel must be enabled.

## Pages and routes

- `GET/PUT /p/{code}/rates/plans/{plan}/companies` opens or saves the company access form.
- `POST /p/{code}/rates/plans/{plan}/companies` adds links. `PUT/DELETE /p/{code}/rates/plans/{plan}/companies/{company}` edits or removes one.
- `GET /p/{code}/finance/city-ledger/companies/{company}/rates` opens the read-only Rates tab.
- Estatell React references are `resources/js/pages/settings/rate-plans/companies.tsx` and `resources/js/components/pms/city-ledger/company-rates-table.tsx`.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestRatePlanCompanySettings`, `TestRatePlanCompanyLinks`, `TestRatePlanCompanyPermissionsAndArchivedPlans` | `RatePlanCompanyAccessTest.php` | Defaults, standalone plans, flags, retained links, permissions and property boundaries |
| `TestCompanyBookingRatesApplyMarketAndChannel`, `TestCompanyRatesTabIsReadOnlyAndPropertyScoped` | `CompanyRatePlanTest.php`, `CompanyMarketTest.php`, `PortalOffersTest.php` | Markets, channels, selected links and read-only Rates tab |
| `TestPublicBookingHidesCompanyRates` | `tests/Feature/BookingEngine/BookingWebsiteRatesTest.php`, `tests/Feature/BookingEngine/BookingOffersApiTest.php` | Company-only plans disappear from public settings and offers and cannot be quoted |

## Decisions made

- Decision 84 allows Only these companies on any active nightly plan, including a plan with its own prices. The derived-only statement in Estatell’s City Ledger guide is out of date.
- The Roommah portal spec represents an unrestricted market as null. Estatell stores an explicit `all` value with the same meaning.
- The Companies form uses Roommah’s existing rate management permission in place of Estatell’s `settings.manage`.
- Roommah opens the Companies form from the Rate plans list alongside Pricing and Child prices, following its existing rate-plan navigation.
- Roommah saves access and market together in the settings form. Individual company channel controls save immediately.
- Public booking follows Estatell’s tested rule for company-only rates. The existing online toggle resumes when the plan returns to Everyone.
