# City ledger companies (6a)

**Scope:** Port (from [features.md](../features.md))
**Status:** Building

## Open questions

None.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/15-city-ledger/01-companies.md`
- Code (read for behaviour only):
  - `app/Actions/CityLedger/CreateCompany.php`
  - `app/Actions/CityLedger/BulkCreateCompanies.php`
  - `app/Actions/CityLedger/UpdateCompany.php`
  - `app/Actions/CityLedger/UpdateCompanyBilling.php`
  - `app/Actions/CityLedger/SuspendCompany.php`
  - `app/Actions/CityLedger/ReactivateCompany.php`
  - `app/Actions/CityLedger/EnableCityLedger.php`
  - `app/Actions/Reservations/UpdateReservationCompany.php` (company link rules; stay link already exists in Roommah `actions/ledger/stay_company.go`)
- Tests (the expected results):
  - `tests/Feature/CityLedger/CompanyTest.php`
  - `tests/Feature/CityLedger/BulkAddCompaniesTest.php`

## What changes for short-term rentals

- **Roles:** Roommah uses `operations` and `cleaning` instead of Estatell's `front_desk` and `housekeeping` (Decisions 18 and 23). `company.view` goes to `owner`, `manager`, `operations`, and `finance`. `company.manage` goes to `owner`, `manager`, and `finance`.
- **Existing Phase 5 companies foundation:** Roommah already created the `companies` table in `2026_12_07_000049_add_reservation_payment_schedules.go` with `id`, `property_id`, `name`, `contact_email`, `status`, `direct_bill_enabled`, `payment_schedule_enabled`, `agent_deposit_percent`, `agent_deposit_hours`, and `agent_full_payment_days`. Phase 6a extends `companies` in place with a forward-only migration and keeps `/p/{code}/settings/companies` working for Phase 5 tests while introducing the full City Ledger Companies surface under `/p/{code}/finance/city-ledger/companies`.
- **Action layer placement:** Company actions stay in `actions/access` (layer 1), where `actions/access/companies.go` already lives, because layer 2 `actions/ledger` (`stay_company.go`, `payment_schedule.go`, `third_party_folios.go`) depends on `companies` and `actions/access` owns `UpdatePaymentMethod` (used by `EnableCityLedger`).
- **Portal and rate-plan tabs deferred to 6g:** `portal_cancel_cutoff_days` and `profile_managed_by_company` are added to `companies` in 6a so billing lock behaviour (`UpdateCompanyBilling`) is testable immediately and 6g does not re-alter `companies`. Portal login creation (`company_users`, `SetCompanyPortalLogin`) and rate-plan company access (`rate_plans.company_access`, `company_rate_plans`) are specified in [company-portal.md](company-portal.md) (6g). In 6a, the company page ships with **Details** and **Credit** tabs (including the existing per-company agent payment schedule overrides when Pay at check-out is selected); **Rates**, **Portal**, **Payments**, and **Statement** tabs join as 6d, 6e, and 6g land.
- **Clashes with `AGENTS.md`:** None in 6a. Companies hold master-data settings (no stored balances or derived totals), use `numeric.Decimal` for `credit_limit`, use typed enums with explicit transitions, and are never deleted (suspend/reactivate instead).

## Dependencies and Roommah files touched

- **Depends on:** Phase 1 roles/permissions, Phase 1 catalogues (`DIRECT_BILL` system payment method), Phase 5 `companies` table and `property_settings` agent payment defaults.
- **Touches:**
  - `database/migrations/` (new forward-only migration extending `companies` and granting `company.view` / `company.manage` to default roles) and `database/migrations/migrations.go`
  - `models/company.go`, `models/company_status.go`, `models/company_type.go`, `models/company_market.go`, `models/role.go`
  - `actions/core/countries.go` (ISO-3166 alpha-2 country list, lookup by code/name, billing address formatter, phone normalization)
  - `actions/access/companies.go`, `actions/access/companies_billing.go`, `actions/access/companies_bulk.go`, `actions/access/city_ledger_enable.go`
  - `integrations/staffsheet/read.go` & `write.go` (raise max XLSX columns from 16 to 26 so 17/19-column detailed company imports work without duplicating XLSX code)
  - `handlers/cityledger/companies/`, `handlers/cityledger/companydetails/`, `handlers/cityledger/companybilling/`, `handlers/cityledger/companycredit/`, `handlers/cityledger/companysuspensions/`, `handlers/cityledger/companybulk/`, `handlers/cityledger/companyimports/`, `handlers/cityledger/companyimporttemplates/`
  - `routes/city_ledger.go`, `routes/property.go`, `routes/staff_navigation.go`
  - `resources/js/pages/Finance/CityLedger/Companies/Index.tsx`, `Show.tsx`, `Bulk.tsx` and `resources/js/components/pms/city-ledger/`
  - `docs/features.md`

## Behaviour

1. **List companies (`company.view`):** Staff open **Finance › Companies** (`GET /p/{code}/finance/city-ledger/companies`). The list displays every company of the current property ordered case-insensitively by name (`lower(name), id`): Name, Type, Market, Credit limit (plain amount with currency in column header), Terms (`30 d` or `—`), Payment mode (`Direct billing` / `Pay at check-out`), and Status badge (`Active` / `Suspended`). Client-side search and status/type filters make no HTTP request.
2. **Add company (`company.manage`):** Clicking **Add company** opens a Sheet (or menu with **Add one** and **Bulk add**) with Company details (name, type, market, contact email, contact phone) and Credit settings (Pay at check-out vs Direct billing radio cards, credit limit, payment terms, `pays_collected_taxes` switch). Saving creates an `active` company, logs `company.created`, flashes `"{name} added."`, and redirects to the company's Details tab. The add sheet never writes tax numbers or billing address fields.
3. **Details tab (`company.view`, save needs `company.manage`):**
   - **Details form** (`PUT .../companies/{company}/details`): edits `name`, `type`, `market`, `contact_email`, and `contact_phone`. Never touches credit, tax, or billing fields. Logs `company.updated` with `{old, attributes}` only when at least one field changed.
   - **Tax numbers and billing address form** (`PUT .../companies/{company}/billing`): edits `brn`, `tin`, `sst_registration_number`, `billing_address_line1`, `billing_address_line2`, `billing_city`, `billing_postal_code`, `billing_state_code`, `billing_country_code`. When `profile_managed_by_company` is `true`, the section renders read-only (with formatted address) and `PUT .../billing` refuses without saving, flashing `"The company manages these details in the company portal."`.
4. **Credit tab (`company.view`, save needs `company.manage`):**
   - **Credit form** (`PUT .../companies/{company}/credit`): edits `direct_bill_enabled`, `pays_collected_taxes`, `credit_limit`, `payment_terms_days`, plus the Phase 5 agent payment schedule fields (`payment_schedule_enabled`, `agent_deposit_percent`, `agent_deposit_hours`, `agent_full_payment_days`) when `direct_bill_enabled` is false. Hiding credit limit / terms (or schedule fields) keeps their saved values if not cleared.
5. **Suspend and reactivate (`company.manage`):**
   - `POST .../companies/{company}/suspend` transitions `active -> suspended`, logs `company.suspended` with `{from, to}`, and flashes `"{name} suspended."`. Already suspended returns false and flashes `"This company is already suspended."`.
   - `POST .../companies/{company}/reactivate` transitions `suspended -> active`, logs `company.reactivated` with `{from, to}`, and flashes `"{name} reactivated."`. Already active returns false and flashes `"This company is already active."`.
   - Companies are never deleted; foreign keys from `stay_groups` and `folios` restrict deletion.
6. **Bulk add (`company.manage`):**
   - Full page at `GET /p/{code}/finance/city-ledger/companies/bulk` with Simple (8 core fields) and Detailed (all 17 fields) mode toggle (remembered in browser localStorage; hiding columns keeps values and displays a hidden-values notice).
   - **Import preview** (`POST .../companies/import`): accepts CSV or XLSX up to 1 MB and 200 data rows, matches headers case-insensitively (`name` required; unknown columns ignored), switches mode to `detailed` if any detailed column is present, parses `type`, `market`, `direct_billing`, and `country` leniently, flags unreadable values per row in `problems`, and writes nothing to the database.
   - **Templates** (`GET .../companies/import-template.{format}?mode=simple|detailed`): serves CSV or XLSX header row for `simple` or `detailed` (404 for other formats).
   - **Submit** (`POST .../companies/bulk`): validates up to 200 rows all-or-nothing, rejects case-insensitive duplicate names within the batch (`rows.{i}.name`: `"This name is in the list twice."`) and against existing companies of the property (`"Another company already uses this name."`), calls `CreateCompany` per row inside one transaction, logs `company.created` per company, and redirects to the list with `"{n} companies added."`.
7. **Enable city ledger (`EnableCityLedger` action):** Activates the property's seeded `direct_bill` payment method via `UpdatePaymentMethod` if it exists and is inactive. Returns `true` when activated, `false` when missing or already active. (`RecordPayment` continues to exclude `MethodDirectBill`.)

## Rules

- **Required fields:** `name` (trimmed, non-blank, max 200 chars) and `type` (`corporate`, `travel_agent`, `government`). Every other field is optional.
- **Name uniqueness:** Case-insensitive unique per property (`UNIQUE (property_id, lower(name))`). The same name is allowed in another property.
- **Email & phone:** `contact_email` trimmed and lowercased, valid email, max 255. `contact_phone` normalized to E.164 using the property's country dial code for local numbers (e.g. `012-345 6789` in `MY` -> `+60123456789`); invalid short strings like `"12"` are rejected.
- **Money (`credit_limit`):** Nullable `numeric.Decimal(12, 2)`, must be `>= 0.00` with at most 2 decimal places (`-1` and `10.123` rejected; `"20000"` normalizes to `"20000.00"`). Empty means no limit (`null`).
- **Payment terms (`payment_terms_days`):** Nullable integer `0..365` (`366` and negative rejected).
- **Billing country (`billing_country_code`):** Nullable ISO-3166 alpha-2 code validated against the country registry (`XX` rejected). Formatted `billingAddress` joins address lines, `{postal} {city}`, and `{state}, {countryName}` — printing country only when street, postcode, or city is set.
- **Direct billing default:** `direct_bill_enabled` is false if omitted in raw POST payload; the Add Company sheet initializes it to `true`.
- **No-op update:** Saving Details, Billing, or Credit with no changed fields writes nothing and logs no `company.updated` activity.
- **Tenant isolation:** Accessing or mutating another property's company returns `404`.
- **Permissions:**

| Permission | Guards | Default roles |
| --- | --- | --- |
| `company.view` | List companies, view company Details/Credit tabs, pick company on booking | Owner, Manager, Operations, Finance |
| `company.manage` | Create, bulk create, import preview/templates, edit Details/Billing/Credit, suspend, reactivate | Owner, Manager, Finance |

## Data

### Table: `companies` (alter existing table)

Existing columns (from `2026_12_07_000049`): `id`, `property_id`, `name`, `contact_email`, `status`, `direct_bill_enabled`, `payment_schedule_enabled`, `agent_deposit_percent`, `agent_deposit_hours`, `agent_full_payment_days`, `created_at`, `updated_at`, `UNIQUE (property_id, id)`, `UNIQUE (property_id, lower(name))`.

New columns added in 6a migration:

| Column | Type | Constraints / Default |
| --- | --- | --- |
| `type` | `varchar(20)` | `not null default 'corporate' check (type in ('corporate', 'travel_agent', 'government'))` |
| `market` | `varchar(20)` | `nullable check (market in ('local', 'international'))` |
| `brn` | `varchar(60)` | `nullable` |
| `tin` | `varchar(60)` | `nullable` |
| `sst_registration_number` | `varchar(60)` | `nullable` |
| `contact_phone` | `varchar(40)` | `nullable` |
| `billing_address_line1` | `varchar(200)` | `nullable` |
| `billing_address_line2` | `varchar(200)` | `nullable` |
| `billing_city` | `varchar(100)` | `nullable` |
| `billing_state_code` | `varchar(60)` | `nullable` |
| `billing_postal_code` | `varchar(20)` | `nullable` |
| `billing_country_code` | `char(2)` | `nullable` |
| `credit_limit` | `numeric(12,2)` | `nullable check (credit_limit >= 0)` |
| `payment_terms_days` | `int` | `nullable check (payment_terms_days between 0 and 365)` |
| `pays_collected_taxes` | `boolean` | `not null default false` |
| `portal_cancel_cutoff_days` | `int` | `nullable check (portal_cancel_cutoff_days >= 0)` |
| `profile_managed_by_company` | `boolean` | `not null default false` |

Additional constraints:
- `CHECK (length(btrim(name)) > 0)`
- Property-scoped (`property_id`), decimal money (`numeric(12,2)`), no stored balances.

### Enums and allowed transitions

- `CompanyType`: `corporate` ("Corporate"), `travel_agent` ("Travel agent"), `government` ("Government").
- `CompanyMarket`: `local` ("Local"), `international` ("International").
- `CompanyStatus`: `active` ("Active", `ToneSuccess`), `suspended` ("Suspended", `ToneNeutral`).
  - Allowed transitions: `active -> suspended`, `suspended -> active`. Self-transitions are refused.

## Pages and routes

| Page / Action | Route | Permission |
| --- | --- | --- |
| Companies list | `GET /p/{code}/finance/city-ledger/companies` | `company.view` |
| Add company | `POST /p/{code}/finance/city-ledger/companies` | `company.manage` |
| Bulk add page | `GET /p/{code}/finance/city-ledger/companies/bulk` | `company.manage` |
| Bulk add submit | `POST /p/{code}/finance/city-ledger/companies/bulk` | `company.manage` |
| Bulk import preview | `POST /p/{code}/finance/city-ledger/companies/import` | `company.manage` |
| Bulk import template | `GET /p/{code}/finance/city-ledger/companies/import-template.{format}` | `company.manage` |
| Company Details tab | `GET /p/{code}/finance/city-ledger/companies/{company}` | `company.view` |
| Company Credit tab | `GET /p/{code}/finance/city-ledger/companies/{company}/credit` | `company.view` |
| Save Details | `PUT /p/{code}/finance/city-ledger/companies/{company}/details` | `company.manage` |
| Save Billing | `PUT /p/{code}/finance/city-ledger/companies/{company}/billing` | `company.manage` |
| Save Credit | `PUT /p/{code}/finance/city-ledger/companies/{company}/credit` | `company.manage` |
| Suspend | `POST /p/{code}/finance/city-ledger/companies/{company}/suspend` | `company.manage` |
| Reactivate | `POST /p/{code}/finance/city-ledger/companies/{company}/reactivate` | `company.manage` |

Sidebar: adds **Companies** in the **Finance** area (`routes/staff_navigation.go`) for users with `company.view`.

Estatell React references: `resources/js/pages/finance/city-ledger/companies/index.tsx`, `show.tsx`, `bulk.tsx` (adapted to Roommah's `AppLayout`, Base UI components, semantic tokens, and file size limits).

## Tests

| Roommah test (`tests/feature/cityledger/`) | Estatell test | Case |
| --- | --- | --- |
| `TestCompanyEnumsAndPermissions` | `CompanyTest.php` | Enum options/transitions; `company.view` vs `company.manage` across Owner, Manager, Finance, Operations, Cleaning |
| `TestCompanyListAndTenantIsolation` | `CompanyTest.php` | Case-insensitive name order, props, cross-property 404 |
| `TestCreateCompanyAndValidation` | `CompanyTest.php` | Create with normalization (`+60123456789`, `20000.00`, `30`), minimal create (name + type), ignores tax/billing fields, rejects blank/duplicate/bad type/phone/email/negative limit/terms > 365, cross-property duplicate allowed |
| `TestUpdateCompanyDetailsAndBilling` | `CompanyTest.php` | Details saves only details + logs diff, no-op logs nothing, billing saves & formats address, refuses when `profile_managed_by_company`, rejects unknown country `XX` |
| `TestUpdateCompanyCreditAndStatus` | `CompanyTest.php` | Credit saves `direct_bill_enabled`, `credit_limit`, `payment_terms_days`, `pays_collected_taxes`, schedule overrides, rejects `-1`/`10.123`/`366`; suspend/reactivate once each + activity logs |
| `TestEnableCityLedger` | `EnableCityLedger.php` | Activates seeded `direct_bill` payment method once, returns false when already active |
| `TestBulkAddCompaniesAndValidation` | `BulkAddCompaniesTest.php` | Bulk page options, create simple + detailed rows atomically, one bad row saves nothing with `rows.N.field` errors, max 200 rows, market saved |
| `TestBulkImportPreviewAndTemplates` | `BulkAddCompaniesTest.php` | Simple CSV lenient parse + problems, market parse, Detailed XLSX switches mode + country by name, rejects missing `name` / > 200 rows / PDF, CSV & XLSX templates |
