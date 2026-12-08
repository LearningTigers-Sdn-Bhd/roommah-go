# Company portal and payment proofs (6g)

**Scope:** Port (from [features.md](../features.md) — sections 14, 23 and Decision 77)
**Status:** Implemented

## Decisions

1. Temporary passwords are returned once on create or reset, with `Cache-Control: private, no-store`, and never stored in recoverable form. To share again, staff reset the password (decision 80).
2. [Rate plan company access](rate-plan-company-access.md) supplies the schema, Company › Rates tab, and booking eligibility filter (decision 81).

## Decisions made

- Keep existing kindless users and property deletion behaviour. The database enforces mutual exclusion across five account kinds.
- Add a unique property and ID index to bank accounts for the property-scoped foreign key from payment proofs. An invoice-linked slip also uses the company in its foreign key.
- Use Roommah's existing sign-in, forced password change and password hashing. Return new credentials directly in the successful response and generate the copy or CSV handoff in the browser. Pending links appear on the dashboard and send email.
- Reuse the staff group booking engine, nightly rate quote and charge routing. The portal requires a named lead guest for each unit and caps the entire booking at 99 units, matching the reference guest limit. Automatic add-ons follow their transaction-code routing rules. The quoted total follows Estatell’s nightly prices and auto-add items. The booking bill applies taxes using each unit’s own lead guest.
- Keep a booking proof attached to the company that held the booking when it was submitted. The portal checks the historical login link before serving the proof, and staff review refuses acceptance after the booking moves to another company.
- Post a verified transfer for the exact amount received, through the existing group payment or AR payment action. A payment already received has no checkout surcharge and keeps the optional reference supplied by the company.
- Roommah's private local disk holds proofs. Staff see proof counts on the group and review proofs in its folios. Portal payment slips that become AR payments can be opened from the Payments tab.
- Staff notifications use the existing inbox and mail delivery. Agent reminders link straight to the booking's Payments tab (decision 88).


## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/23-company-portal/01-company-portal.md`, `docs/15-city-ledger/01-companies.md` (Portal & Rates tabs), `docs/15-city-ledger/03-ar-payments.md` (Payment slips), `docs/15-city-ledger/06-agent-payment-schedule.md` (Payment proof)
- Code (read for behaviour only):
  - `app/Actions/CityLedger/SetCompanyPortalLogin.php`, `AcceptCompanyLink.php`, `DeclineCompanyLink.php`, `ResendCompanyLinkInvitation.php`, `ResetCompanyUserTemporaryPassword.php`, `ExportCompanyTemporaryPasswords.php`, `UpdatePortalCompanyDetails.php`, `AcceptCompanyPaymentSlip.php`
  - `app/Actions/Portal/CreatePortalReservation.php`, `CancelPortalReservation.php`, `RequestPortalCancellation.php`, `UpdatePortalReservationGuests.php`, `AddPortalUnitGuest.php`, `UploadPaymentProof.php`, `UploadCompanyPaymentSlip.php`, `NotifyReservationStaff.php`
  - `app/Actions/Payments/AcceptPaymentProof.php`, `RejectPaymentProof.php`
- Tests (the expected results):
  - `tests/Feature/CityLedger/CompanyPortalLoginTest.php`, `SetCompanyPortalLoginTest.php`
  - `tests/Feature/Portal/CompanyLinkActionsTest.php`, `CompanyUserSignInTest.php`, `EnsurePortalAccessTest.php`, `PortalCompanyTest.php`, `PortalDashboardTest.php`, `PortalNavigationTest.php`, `PortalPropertyListTest.php`, `PortalPropertyDashboardTest.php`, `PortalSharedPropsTest.php`, `PortalOffersTest.php`, `PortalBookingCreateTest.php`, `PortalBookingsTest.php`, `PortalStatementsTest.php`, `PaymentProofTest.php`, `PaymentSlipTest.php`

## What changes for short-term rentals

- **Phase-ordered omissions:** Estatell's portal includes dorm beds (Phase 7), packages (Phase 7), and boats/transfers (Phase 10). In Phase 6g, Roommah's portal supports nightly unit-type bookings (with Roommah's existing child prices, auto-add charge items, stay discounts, and multi-unit `stay_groups`) and omits dorm beds, packages, boats, and transfers until those phases land.
- **Clashes with `AGENTS.md` / Roommah conventions and how Roommah resolves them:**
  1. **Zero recoverable temporary passwords:** Follow `staff-bulk-create.md` and return the password only in the response that creates it.
  2. **Five mutually exclusive user kinds:** Roommah's `users` table already enforces exclusivity among `admin`, `staff` (`property_id`), `partner` (`partner_id`), and `unit_owner` (`is_unit_owner`). Adding `is_company_user` updates the Postgres `CHECK` constraint so `num_nonnulls(property_id, partner_id) + is_admin::int + is_unit_owner::int + is_company_user::int <= 1`. Also update `actions/access/login_redirect.go` (`is_company_user -> /portal`) and ensure support sessions, staff queries, and owner-portal guards exclude `is_company_user`.
  3. **Private file storage (no Spatie Media Library):** Payment proof uploads (JPG, PNG, WEBP, PDF up to 10 MB) are stored on Roommah's private storage disk (`private/payment-proofs/{property_id}/{uuid}.{ext}`) using `go.laravel.com/storage` and streamed only through authorization-checked handlers (matching `guest_identity_documents` and `registration_cards`).
  4. **Idempotent payment acceptance:** Accepting a booking proof calls `RecordPayment` with `idempotency_key = "proof:{id}"` (purpose Advance); accepting a company payment slip calls `RecordArPayment` with `idempotency_key = "slip:{id}"`. Proof rows themselves are never payments — the ledger remains the single source of truth.
  5. **Specific portal error messages:** Portal booking refusals use clear, actionable messages without leaking internal codes or other properties/companies.

## Dependencies and Roommah files touched

- **Depends on:** 6a (`city-ledger-companies.md`), 6b (`agent-payment-schedule.md`), 6c (`ar-invoices.md`), 6d (`ar-payments.md`), 6e (`credit-control.md`), Phase 5 property bank accounts (`property_bank_accounts`), Phase 5 booking sources (`Company / Travel agent` system source).
- **Touches:**
  - `database/migrations/` (add `users.is_company_user` + mutual exclusivity check; create `company_users` and `payment_proofs`; add `stay_groups.cancellation_requested_at/cancellation_requested_by`) and `database/migrations/migrations.go`
  - `models/user.go`, `models/company_user.go`, `models/payment_proof.go`, `models/stay_group.go`
  - `guards/portal.go` (`EnsurePortalAccess`: requires `is_company_user`, active `company_users` link for `{code}`, and `property.status == live`; returns `404` otherwise)
  - `actions/access/company_portal_login.go`, `actions/access/login_redirect.go`, `actions/access/companies.go` (wire `portal_email` & `portal_cancel_cutoff_days` into create/update/bulk)
  - `actions/ledger/payment_proofs.go`, `actions/ledger/company_payment_slips.go` (layer 2: upload, accept, reject proofs & slips)
  - `actions/portal/` (layer 3: dashboard, offers/quoting, create/cancel/request-cancel booking, edit/add guests, company details, statements)
  - `mails/company_link_invitation.go` & staff notifications (`portal_booking_created`, `portal_booking_cancelled`, `portal_cancellation_requested`, `payment_slip_received`)
  - `handlers/portal/` (dashboard, properties, property dashboard, bookings, offers, booking guests, cancellations, statements, company details, payment proofs, payment slips)
  - `handlers/cityledger/companyportal/`, `handlers/cityledger/paymentslips/`, `handlers/folio/paymentproofs/`
  - `routes/portal.go`, `routes/city_ledger.go`, `routes/web.go`
  - `resources/js/layouts/portal-layout.tsx`, `resources/js/pages/Portal/...`, Company › Portal tab, Reservation › Folio payment proof review table, Company › Payments slips table

## Behaviour

1. **Portal login lifecycle (`company.manage`):**
   - Managed via a single optional **Portal login email** field and **Free cancellation until [n] days before arrival** (`portal_cancel_cutoff_days`) on the Add Company sheet, Company › Portal tab, and Bulk Add.
   - Rules when saving `portal_email`:
     - Empty: revokes any open (`pending`/`active`) `company_users` link (`company.portal-login-removed`).
     - Unchanged: no-op.
     - New email: creates `users` (`is_company_user = true`, `name = company.name`, `email_verified_at = now`, `must_change_password = true`, 14-day `temporary_password_expires_at`) and an `active` `company_users` link.
     - Existing active company user (not linked to another company at this property): creates a `pending` link and sends `CompanyLinkInvitation` (in-app + email).
     - Staff/admin/partner/unit-owner account or open staff/partner invitation: refuses `"This email belongs to another kind of Roommah account."`.
     - Deactivated company user: refuses `"This login is not available."`.
     - Email already linked (`pending`/`active`) to another company at this property: refuses `"This email is already the portal login of another company here."`.
     - Suspended company: refuses any change to `portal_email` or `portal_cancel_cutoff_days` and keeps existing link.
   - **Resend invitation** (`POST .../portal/resend`): resends `CompanyLinkInvitation` for a `pending` link, updates `last_sent_at`.
   - **Reset temp password** (`POST .../portal/reset`): allowed only while `must_change_password = true` and the user has no `active` link at another property. Logs `company.portal-temp-password-reset`.
   - **Accept / Decline link** (company user on `/portal`): Accept transitions `pending -> active` (refused if company Suspended or property not Live: `"This property is not open yet."`), logs `company-user.link-accepted`. Decline transitions `pending -> revoked`, logs `company-user.link-declined`.
2. **Rate plan visibility:**
   - Use `inventory.CompanyBookingRatePlans` with `inventory.CompanyRatePortal` for offers and booking validation. The filter applies the rate plan's access, market and portal settings to the active company at the current property.
3. **Portal navigation & dashboards:**
   - `/portal`: pending invitations (Accept/Decline), upcoming arrivals (next 7 days across active links at Live properties), linked properties summary (up to 5), recent bookings (5 newest).
   - `/portal/properties`: cards per linked property showing open AR balance (floor `0.00`, no cross-currency sum) and 7-day arrivals; non-Live properties appear disabled (`"Not open yet"` / `"Suspended"`).
   - `/portal/{code}`: property dashboard with company status, cancellation cutoff note, 4 stats (Open balance, Overdue, Arrivals 7d, Credit available from `CreditExposure`), upcoming arrivals, open invoices, and recent bookings.
4. **Portal booking, guest edits, and cancellation:**
   - `GET /portal/{code}/bookings/new` + `POST /portal/{code}/bookings/offers` (throttled): picks Rate plan before Unit type, up to 20 lines, 1–99 units per line, child ages, one lead guest per unit (always new guest records; no guest search/autocomplete). Server reprices on submit and refuses `price_changed` if total differs from `expected_total`.
   - Saves as `confirmed` `stay_group` with `Company / Travel agent` booking source, `billing_mode = master_pays`, `payer_company_id = company.id`, auto-add charge items routed to Master folio via manual routing rules, and enforces `CreditCheck` (no override in portal). Suspended companies cannot book.
   - **Bookings detail** (`/portal/{code}/bookings/{group}` + `/guests` + `/payments` link tabs): shows units (no physical unit numbers, no staff notes, no folio internals), editable guest details + add sharer until check-in and not after arrival date (respecting unit capacity), and Payments tab.
   - **Cancel:** On or before `arrival_date - portal_cancel_cutoff_days`, cancels whole booking free (`CancelPortalReservation`, notifies staff). After cutoff or when cutoff is null, **Request cancellation** sets `cancellation_requested_at/by` once and notifies staff (`PortalCancellationRequested`). Suspended companies are read-only.
5. **Company details (`/portal/{code}/company`):**
   - Company user edits contact email/phone, BRN/TIN/SST, billing address, and the `"Only we manage our tax and billing details"` switch (`profile_managed_by_company`). Allowed even when Suspended. Logs `company.updated`.
6. **Statements (`/portal/{code}/statements`, `/invoices`, `/payments`, `/slips`):**
   - Summary tiles: Balance, Overdue, Credit (from `StatementBuilder` & `AgingReport`). Hides voided invoices/payments (404 on PDFs) and never exposes internal allocations. Shows **Payments on bookings** outside AR balance.
7. **Payment proofs & payment slips (Decision 77):**
   - **On a booking (`/portal/{code}/bookings/{group}/payments`):** Any active company (direct bill or pay-per-booking) with `leftToPay > 0` can upload JPG/PNG/WEBP/PDF (<= 10 MB), amount (`> 0`), optional bank reference, and `bank_account_id` (**Paid into**: auto-selected if property has 1 active bank account, required if 2+, optional if 0).
     - While a company folio on the booking is Open -> saves reservation proof (`stay_group_id` set, `company_id = null`, `ar_invoice_id = null`); unpaid schedule stage displays **Proof received**.
     - Once invoiced with no open company folio -> saves company payment slip (`stay_group_id = null`, `company_id` set, `ar_invoice_id = openInvoice.id`) and notifies staff with `city-ledger.payment` (`PaymentSlipReceived`).
     - Closed/cancelled booking with nothing open -> refuses `"This booking is closed. Contact the property."`.
   - **On Statements (`/portal/{code}/statements/payment-slips`):** Companies on direct billing (or with an open AR invoice) send an account slip (`company_id` set, `stay_group_id = null`, `ar_invoice_id = null`). Pay-per-booking companies with no open invoices receive `"Your company pays per booking. Send the proof on the booking."`.
   - **Staff review:**
     - **Booking proof** (Reservation › Folio tab, `payment.record`): offers only active `bank_transfer` payment methods (falling back to all manual methods if property has no bank transfer method). **Accept** calls `RecordPayment` (Advance, key `proof:{id}`, proof's reference) on open Master folio (else first live unit folio), marks proof `accepted` with `payment_id`, logs `payment_proof.accepted`. **Reject** requires reason (<= 500 chars), marks `rejected`, logs `payment_proof.rejected`.
     - **Company payment slip** (Company › Payments tab, `city-ledger.payment`): **Accept** calls `RecordArPayment` (key `slip:{id}`, slip's reference). If `ar_invoice_id` is set and Open, allocates up to that invoice's balance first (`AllocateArPayment`), then runs `AutoAllocateArPayment` for the remainder (oldest due first; excess stays as company credit). Marks slip `accepted` with `ar_payment_id`, logs `payment_slip.accepted`. **Reject** requires reason, marks `rejected`, logs `payment_proof.rejected`.

## Rules

Exact reference numbers from `PaymentProofTest.php` and `PaymentSlipTest.php`:

- **Booking proof:** RM `200.00` booking -> upload RM `200.00` proof (`MBB-778812`) -> schedule stage status becomes `proof`. Accepting records RM `200.00` Advance payment (`MBB-778812`) once; second accept fails. After checkout with RM `80.00` accepted proof -> `paid = 80.00`, `left = 120.00`, statement `bookingPayments` shows `80.00` with AR closing balance `0.00`.
- **Invoiced booking slip priority:** Older open invoice RM `300.00` (`due 2026-09-30`) + booking's invoice RM `200.00` (`due 2026-11-13`). Uploading RM `250.00` slip on the booking and accepting allocates RM `200.00` to the booking's invoice (marking it `settled`) and RM `50.00` to the older invoice.
- **Account slip & summary tiles:** Open invoice RM `500.00` (`due 2026-09-30`, business date `2026-10-14`):
  - Before payment: `balance = 500.00`, `overdue = 500.00`, `credit = 0.00`.
  - Accept RM `200.00` slip -> invoice balance `300.00`, statement closing `300.00`.
  - Accept RM `700.00` slip on RM `500.00` invoice -> `balance = -200.00`, `overdue = 0.00`, `credit = 200.00`.
- **Bank account selection:** 0 active accounts -> `bank_account_id = null`; 1 active account -> auto-filled; 2+ active accounts -> required (`"Choose the account you paid into."`), inactive or foreign property account rejected.
- **Upload limits:** File mime/ext must be `jpg`, `jpeg`, `png`, `webp`, or `pdf`, max 10 MB; `amount > 0` with <= 2 decimals.

## Data

### Table: `company_users`

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `bigint` | primary key, identity |
| `property_id` | `bigint` | `not null references properties(id)` |
| `company_id` | `bigint` | `not null`, FK `(property_id, company_id) references companies(property_id, id)` |
| `user_id` | `bigint` | `not null references users(id)` |
| `status` | `varchar(16)` | `not null check (status in ('pending', 'active', 'revoked'))` |
| `invited_by` | `bigint` | `not null references users(id)` |
| `last_sent_at` | `timestamptz` | `nullable` |
| `accepted_at` | `timestamptz` | `nullable` |
| `revoked_at` | `timestamptz` | `nullable` |
| `created_at` | `timestamptz` | `not null default now()` |
| `updated_at` | `timestamptz` | `not null default now()` |

- `CREATE UNIQUE INDEX company_users_company_open_unique ON company_users(company_id) WHERE status IN ('pending', 'active')`
- `CREATE UNIQUE INDEX company_users_property_user_open_unique ON company_users(property_id, user_id) WHERE status IN ('pending', 'active')`
- `CHECK (status <> 'active' OR accepted_at IS NOT NULL)` and `CHECK (status <> 'revoked' OR revoked_at IS NOT NULL)`

### Table: `payment_proofs`

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `bigint` | primary key, identity |
| `property_id` | `bigint` | `not null references properties(id)` |
| `stay_group_id` | `bigint` | `nullable`, FK `(property_id, stay_group_id) references stay_groups(property_id, id)` |
| `company_id` | `bigint` | `nullable`, FK `(property_id, company_id) references companies(property_id, id)` |
| `ar_invoice_id` | `bigint` | `nullable`, FK `(property_id, company_id, ar_invoice_id) references ar_invoices(property_id, company_id, id)` |
| `bank_account_id` | `bigint` | `nullable`, FK `(property_id, bank_account_id) references property_bank_accounts(property_id, id)` |
| `uploaded_by` | `bigint` | `not null references users(id)` |
| `amount` | `numeric(12,2)` | `not null check (amount > 0)` |
| `reference` | `varchar(100)` | `nullable` |
| `file_path` | `text` | `not null` |
| `file_name` | `varchar(255)` | `not null` |
| `file_mime` | `varchar(100)` | `not null` |
| `file_size` | `bigint` | `not null check (file_size > 0)` |
| `status` | `varchar(16)` | `not null default 'submitted' check (status in ('submitted', 'accepted', 'rejected'))` |
| `reject_reason` | `varchar(500)` | `nullable` |
| `reviewed_by` | `bigint` | `nullable references users(id)` |
| `reviewed_at` | `timestamptz` | `nullable` |
| `payment_id` | `bigint` | `nullable references payments(id)` |
| `ar_payment_id` | `bigint` | `nullable references ar_payments(id)` |
| `created_at` | `timestamptz` | `not null default now()` |
| `updated_at` | `timestamptz` | `not null default now()` |

- `CHECK ((stay_group_id IS NOT NULL) <> (company_id IS NOT NULL))`
- `CHECK (ar_invoice_id IS NULL OR company_id IS NOT NULL)`
- `CHECK (status <> 'accepted' OR (payment_id IS NOT NULL) <> (ar_payment_id IS NOT NULL))`
- `CHECK (status <> 'rejected' OR length(btrim(reject_reason)) > 0)`

### Enums and allowed transitions

- `CompanyUserStatus`: `pending`, `active`, `revoked`. Transitions: `pending -> active | revoked`, `active -> revoked`. `revoked` is terminal.
- `CompanyAccess`: `everyone`, `all`, `selected`.
- `PaymentProofStatus`: `submitted`, `accepted`, `rejected`. Transitions: `submitted -> accepted | rejected`. `accepted` and `rejected` are terminal.

## Pages and routes

### Portal routes (`is_company_user` + `EnsurePortalAccess` on `{code}`)

| Surface | Route |
| --- | --- |
| Portal dashboard | `GET /portal` |
| Linked properties | `GET /portal/properties` |
| Accept / Decline link | `POST /portal/links/{link}/accept`, `POST /portal/links/{link}/decline` |
| Property dashboard | `GET /portal/{code}` |
| Bookings list, create, store, offers | `GET/POST /portal/{code}/bookings`, `GET /portal/{code}/bookings/new`, `POST /portal/{code}/bookings/offers` |
| Booking tabs (Units, Guests, Payments) | `GET /portal/{code}/bookings/{group}`, `.../guests`, `.../payments` |
| Edit / Add booking guests | `PUT /portal/{code}/bookings/{group}/guests/{guest}`, `POST /portal/{code}/bookings/{group}/guests` |
| Cancel / Request cancel | `POST /portal/{code}/bookings/{group}/cancel`, `POST /portal/{code}/bookings/{group}/cancellation-requests` |
| Booking payment proof upload & file | `POST /portal/{code}/bookings/{group}/payment-proofs`, `GET .../payment-proofs/{proof}/file` |
| Statements tabs & PDFs | `GET /portal/{code}/statements` (+ `/invoices`, `/payments`, `/slips`, `/pdf`, `/invoices/{invoice}/pdf`, `/payments/{payment}/receipt`) |
| Account payment slip upload & file | `POST /portal/{code}/statements/payment-slips`, `GET .../payment-slips/{slip}/file` |
| Company details | `GET/PUT /portal/{code}/company` |

### Staff routes added in 6g

| Surface | Route | Permission |
| --- | --- | --- |
| Company Rates tab | `GET /p/{code}/finance/city-ledger/companies/{company}/rates` | `company.view` |
| Company Portal tab & actions | `GET/PUT .../companies/{company}/portal`, `POST .../portal/resend`, `POST .../portal/reset` | `company.view` / `company.manage` |
| Accept/Reject/File booking proof | `POST /p/{code}/stay-groups/{group}/payment-proofs/{proof}/{accept\|reject}`, `GET .../file` | `payment.record` / `reservations.view` |
| Accept/Reject/File company slip | `POST /p/{code}/finance/city-ledger/companies/{company}/payment-slips/{slip}/{accept\|reject}`, `GET .../file` | `city-ledger.payment` / `company.view` |

Estatell React references: `resources/js/pages/portal/...`, `resources/js/layouts/portal-layout.tsx`, `resources/js/components/portal/portal-pay-dialog.tsx`, `resources/js/components/payments/payment-proof-review.tsx`.

## Tests

| Roommah test (`tests/feature/portal/` & `tests/feature/cityledger/`) | Estatell test | Case |
| --- | --- | --- |
| `TestCompanyPortalLoginLifecycle` | `CompanyPortalLoginTest.php`, `SetCompanyPortalLoginTest.php` | Create login, invite existing company user, resend, reset rules, revoke on clear, refuse staff/deactivated/duplicate/suspended |
| `TestPortalAccessLinksAndDashboards` | `EnsurePortalAccessTest.php`, `CompanyLinkActionsTest.php`, `PortalDashboardTest.php`, `PortalPropertyDashboardTest.php` | Accept/decline link, 404 for unlinked/non-live property, stats & arrivals, suspended read-only |
| `TestPortalOffersBookingGuestsAndCancel`, `TestPortalCancellationRequestAfterCutoffIsIdempotent` | `PortalOffersTest.php`, `PortalBookingCreateTest.php`, `PortalBookingsTest.php` | Rate plan visibility + market filtering, price-changed guard, credit limit refusal, guest edit & sharer capacity, free cancel before cutoff vs request after cutoff |
| `TestPortalCompanyDetailsAndVoidDocuments` | `PortalCompanyTest.php`, `PortalStatementsTest.php` | `profile_managed_by_company` toggle, statement tabs, void docs hidden (404), cross-company 404 |
| `TestBookingProofsPostAdvanceOnceAndRemainOutsideAr`, `TestInvoicedBookingSlipAllocatesToBookingFirst`, `TestAccountSlipBalancesAndBankAccounts`, `TestProofUploadRejectAndFileIsolation` | `PaymentProofTest.php`, `PaymentSlipTest.php` | Booking proof upload/accept/reject (`200.00`, `80.00`), bank account rules, invoiced booking slip fills target invoice first (`200.00` + `50.00`), account slip summary (`500.00`, `300.00`, `-200.00` credit), permissions & 404 isolation |
