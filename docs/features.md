# Feature inventory

Feature inventory for Roommah and its implementation roadmap.

Built from the reference feature docs (`docs/01`–`docs/37`), every action module in `app/Actions/`, the service, controller, job, command, notification and feature-flag lists, and the READMEs of `estatell-kiosk`, `estatell-keyport` and `elock-dock`. Snapshot taken 2026-12-04.

## Scope labels

| Label | Meaning |
| --- | --- |
| **Core** | Needed for the first working Roommah. Build in phases 1–3 of the [roadmap](roadmap.md) |
| **Port** | Port as it is in the reference product, after the core |
| **Adapt** | Port, but change it for short-term rentals (the note says how) |
| **Out** | Outside Roommah’s scope |
| **New** | Not in the reference product. Short-term-rental need, to confirm with the user |

The scope column records the agreed plan. Only the user changes a label (see [AGENTS.md](../AGENTS.md#decisions-that-need-the-user)).

Reference paths below are relative to `../estatell/estatell/`. "Flag" is the source feature-flag class in `app/Features/`.

## 01 Platform (super-admin)

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Platform admins | `docs/01-platform/01-platform-admins.md` | Core | Done — see [foundation](specs/foundation.md) and [account security](specs/account-security.md) |
| Platform settings | `docs/01-platform/02-platform-settings.md` | Core | Done — see [foundation](specs/foundation.md) |
| Feature flags per property | `docs/01-platform/03-feature-flags.md` | Core | Done — see [foundation](specs/foundation.md#behaviour) |
| Impersonation (support access, with audit and "support access used" email) | `docs/01-platform/04-impersonation.md` | Port | Done — see [platform and partners](specs/platform-and-partners.md) |
| Admin property list, suspend, reactivate, move to partner | `docs/01-platform/05-admin-properties.md` | Core | Done — see [platform and partners](specs/platform-and-partners.md) |
| Demo properties | `docs/01-platform/06-demo-properties.md`, `docs/deployment/` | Port | Done: Dedicated demo deployment with a manual reset — see [platform and partners](specs/platform-and-partners.md) |
| Sign-in log | `docs/01-platform/07-sign-in-log.md` | Port | Done: Admin directory with user and result filters and 90-day retention — see [platform and partners](specs/platform-and-partners.md) |
| Contact enquiries (public form, admin inbox) | `docs/01-platform/08-contact-enquiries.md` | Port | Done — see [platform and partners](specs/platform-and-partners.md) |
| New-device check (email code on new device) | `docs/01-platform/09-new-device-check.md` | Port | Done — see [account-security.md](specs/account-security.md) |
| Admin dashboard | `docs/01-platform/10-admin-dashboard.md` | Port | Done: Analytics dashboard, collapsible themed sidebar, breadcrumbs, page and property search, one-click display mode, linked property tiles, status donut, property directory with status tabs and a property page with Overview, Staff, Features, OTA checklist, Channels, Chat and API and Commissions tabs, recent activity, operational tasks, growth, commission revenue and next payout — see [platform and partners](specs/platform-and-partners.md) |
| Partners (resellers): invite, bulk create, temp passwords, signup codes, can-create-properties | `app/Actions/Platform/*Partner*`, `docs/17-onboarding/05-partners.md` | Port | Done — see [platform and partners](specs/platform-and-partners.md) |
| OTA connection checklist | `app/Actions/Platform/*OtaCredential*` | Adapt | Done — hosts record connection progress and admins verify it — see [platform and partners](specs/platform-and-partners.md) |
| Support money-correction notice | `app/Actions/Platform/NotifySupportMoneyCorrection.php` | Port | Done — immediate owner inbox notice and session summary — see [platform and partners](specs/platform-and-partners.md) |
| Public landing and service pages | `app/Services/Landing/ServicePages.php` | Adapt | Done — One homepage with a custom Roommah wordmark, sticky navigation, feature showcase, product tour, pricing and an enquiry form — see [platform and partners](specs/platform-and-partners.md) |

## 02 Property

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Properties, property code, country change | `docs/02-property/01-properties.md` | Core | Done |
| Property settings, profile, business details, logo, photos | `docs/02-property/02-property-settings.md` | Core | Done |
| Seed property defaults | `docs/02-property/03-seed-property-defaults.md` | Core | Done: Existing operating defaults seed idempotently — see [foundation](specs/foundation.md) |
| Age groups | `docs/02-property/04-age-groups.md` | Port | Done |
| Printing settings (header, documents, prefixes) | `docs/02-property/05-printing-settings.md` | Port | Done |

## 03 Staff

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Staff and invitations, bulk create | `docs/03-staff/01-staff-and-invitations.md` | Core | Done — see [spec](specs/staff-bulk-create.md) |
| Roles and permissions | `docs/03-staff/02-roles-and-permissions.md` | Core | Done — see [foundation](specs/foundation.md) |
| Temporary passwords and export | `docs/03-staff/03-temp-passwords.md` | Port | Done: One-time audited CSV for bulk-created property owners, 14-day expiry and mandatory first password change — see [platform and partners](specs/platform-and-partners.md) |
| Property groups | `docs/03-staff/04-property-groups.md` | Core | Done: Management companies run many properties |
| Group mode: cross-property dashboard, forecast, reports, timeline, reservations | `docs/03-staff/05-group-mode.md`, `app/Services/Group/` | Core | Done: Cross-property dashboard, forecast, reports, timeline, reservations and exports scoped by membership and role — see [reports-requests-group.md](specs/reports-requests-group.md) |

## 04 Notifications

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Notification types (about 48 in `app/Notifications/`) | `docs/04-notifications/01-notification-types.md` | Port | Done for all built modules (34 staff types with channel & mandatory opt-out rules, plus guest/auth/partner mails; POS, concierge checkout/refund, channel removal, and dorm strategy notifications deferred until their modules exist) — see [notification-types.md](specs/notification-types.md) |
| Notification preferences (user and property) | `docs/04-notifications/02-notification-preferences.md` | Port | Done (per-user mail & in-app preferences + staff inbox) — see [operations.md](specs/operations.md) |
| Mail log and delivery events (Resend) | `docs/04-notifications/03-mail-log.md` | Port | Done (PII-free mail log viewer; Resend delivery webhooks update each status) — see [operations.md](specs/operations.md) |
| Guest emails | `docs/04-notifications/04-guest-emails.md` | Core | Done (queued confirmation, pre-arrival, check-in details, receipt + property template overrides) — see [operations.md](specs/operations.md) |

## 05 Rooms → Units

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Room types → unit types, photos, amenities | `docs/05-rooms/01-room-types.md` | Core | Done (unit types CRUD, archive/restore) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Rooms and room groups → units and groups | `docs/05-rooms/02-rooms-and-groups.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Beds (dorms), bed room types (Flag `BedRoomTypes`) | `docs/05-rooms/03-beds.md` | Port | Done — see [dorm-beds.md](specs/dorm-beds.md) |
| Room blocks and statuses (out of order, owner block) | `docs/05-rooms/04-room-blocks-and-statuses.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |

## 06 Catalogues

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Transaction codes and versions | `docs/06-catalogues/01-transaction-codes.md` | Core | Done |
| Charge items | `docs/06-catalogues/02-charge-items.md` | Core | Done: Cleaning fee, extra guest fee |
| Taxes (SST, tourism tax, service charge) | `docs/06-catalogues/03-taxes.md` | Core | Done. Each tax applies only to its linked codes — see [tax links](specs/tax-links.md) |
| Payment methods | `docs/06-catalogues/04-payment-methods.md` | Core | Done |
| Discounts | `docs/06-catalogues/05-discounts.md` | Port | Done — see [spec](specs/discount-catalogue.md) |
| Room revenue policy | `docs/06-catalogues/06-room-revenue.md` | Core | Done |
| Bank accounts | `docs/06-catalogues/07-bank-accounts.md` | Port | Done — see [spec](specs/property-bank-accounts.md) |
| Code rename | `docs/06-catalogues/08-code-rename.md` | Port | Done — see [spec](specs/transaction-code-rename.md) |
| Day-use taxes | `app/Actions/Catalogues/*DayUseTaxes*` | Port | Done ([spec](specs/day-use.md)) |

## 07 Meals

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Meal periods | `docs/07-meals/01-meal-periods.md` | Port | Done — see [meals.md](specs/meals.md) |
| Meal entitlements | `docs/07-meals/02-meal-entitlements.md` | Port | Done — see [meals.md](specs/meals.md) |

## 08 Rates

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Rate plans (archive, restore, reorder) | `docs/08-rates/01-rate-plans.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Rate plan company access | `docs/08-rates/01-rate-plans.md` | Core | Done — see [rate-plan-company-access.md](specs/rate-plan-company-access.md) |
| Daily rates and restrictions (min stay, closed to arrival) | `docs/08-rates/02-daily-rates-and-restrictions.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Pricing strategies (per room, per guest, per bed, package) | `docs/08-rates/03-pricing-strategies.md` | Adapt | Done (per unit, per guest, per bed, occupancy prices, package) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md), [dorm-beds.md](specs/dorm-beds.md) and [packages.md](specs/packages.md) |
| Derived rate plans | `docs/08-rates/04-derived-rate-plans.md` | Port | Done — see [spec](specs/derived-rate-plans.md) |
| Rate calendar and bulk rates | `app/Actions/Rates/SaveRateCalendarChanges.php`, `SaveBulkRates.php` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Length-of-stay discounts (weekly, monthly) | `app/Actions/Rates/SaveRatePlanStayDiscounts.php` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Child prices | `app/Actions/Rates/SaveRatePlanChildPrices.php` | Port | Done — see [spec](specs/child-prices.md) |

## 09 Packages

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Inclusions | `docs/09-packages/01-inclusions.md` | Port | Done — see [packages.md](specs/packages.md) |
| Package prices | `docs/09-packages/02-package-prices.md` | Port | Done — see [packages.md](specs/packages.md) |
| Package activities | `docs/09-packages/03-package-activities.md` | Port | Done — see [packages.md](specs/packages.md) |
| Cross-property packages | `docs/09-packages/04-cross-property-packages.md` | Port | Done — see [packages.md](specs/packages.md) |
| Day packages | `docs/09-packages/05-day-packages.md` | Port | Done — see [packages.md](specs/packages.md) |

## 10 Availability

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Availability service (night, day use, free units) | `docs/10-availability/01-availability-service.md`, `app/Services/Availability/` | Core | Done ([nightly availability](specs/inventory-and-bookings.md), [day-use availability](specs/day-use.md)) |

## 11 Guests

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Guest profiles, notes, tags, VIP, blacklist, bulk update | `docs/11-guests/01-guest-profiles.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Identity documents (with access log, expiry purge) | `docs/11-guests/02-identity-documents.md` | Core | Done (encrypted numbers, private scan streaming, reveal logs) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Matching and merging | `docs/11-guests/03-matching-and-merging.md` | Port | Done — see [spec](specs/guest-matching-and-merge.md) |
| Privacy (anonymise) | `docs/11-guests/04-privacy.md` | Core | Done (PDPA anonymization) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| MyKad reader | `docs/11-guests/05-mykad-reader.md` | Port | Done (server side only: desk MyKad scan ingest with blind-index matching, encrypted IC & private portrait storage, and installer redirects; front-desk reader bridge app deferred per Decision 106) — see [mykad-reader.md](specs/mykad-reader.md) |
| Guest tax details | `app/Actions/Guests/SetGuestTaxDetails.php` | Port | Done. See [spec](specs/commissions-einvoice-accounting.md) |

## 12 Reservations

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Reservation shape | `docs/12-reservations/01-reservation-shape.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Group bookings | `docs/12-reservations/02-group-bookings.md` | Port | Done — see [spec](specs/group-bookings.md) |
| Bed bookings | `docs/12-reservations/03-bed-bookings.md` | Port | Done — see [dorm-beds.md](specs/dorm-beds.md) |
| Add-ons (nightly, scheduled, auto) | `docs/12-reservations/04-add-ons.md` | Port | Done — see [spec](specs/reservation-add-ons.md) |
| Booking form | `docs/12-reservations/05-booking-form.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Reservation page | `docs/12-reservations/06-reservation-page.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Booking scenarios seeder | `docs/12-reservations/07-booking-scenarios-seeder.md` | Port | Done (`booking-scenarios` seeder replaying 28 single, group and dorm scenarios with night audit) — see [booking-scenarios-seeder.md](specs/booking-scenarios-seeder.md) |
| Booking summary | `docs/12-reservations/08-booking-summary.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Change night price | `docs/12-reservations/09-change-night-price.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Day use | `docs/12-reservations/10-day-use.md` | Port | Done for whole-unit selling ([spec](specs/day-use.md)) |
| Booking sources | `docs/12-reservations/11-booking-sources.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Past and migrated stays | `docs/12-reservations/12-past-and-migrated-stays.md` | Port | Done. Historical, migrated and old stays with go-live posting rules. See [past and migrated stays](specs/past-and-migrated-stays.md). |
| Sales person | `docs/12-reservations/12-sales-person.md` | Port | Done — see [spec](specs/reservation-sales-person.md) |
| Arrival import | `docs/12-reservations/13-arrival-import.md` | Port | Done — see [spec](specs/arrival-import.md) |
| Change guests | `docs/12-reservations/14-change-guests.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Market segments | `docs/12-reservations/15-market-segments.md` | Port | Done — see [spec](specs/market-segments.md) |
| Remarks | `docs/12-reservations/16-remarks.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Payment schedule | `app/Actions/Reservations/SetReservationPaymentSchedule.php` | Port | Done — see [spec](specs/reservation-payment-schedules.md) |
| Reservation company link | `app/Actions/Reservations/UpdateReservationCompany.php` | Port | Done. Staff assignment and portal bookings use the property’s company and credit rules. See [spec](specs/company-portal.md). |

## 13 Folio

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Folios and lines | `docs/13-folio/01-folios-and-lines.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Posting charges (idempotent, night lines) | `docs/13-folio/02-posting-charges.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Routing rules | `docs/13-folio/03-routing.md` | Port | Done — see [spec](specs/folio-routing.md) |
| Folio discounts | `docs/13-folio/04-folio-discounts.md` | Port | Done — see [spec](specs/folio-discounts.md) |
| Folio page | `docs/13-folio/05-folio-page.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Folio invoice | `docs/13-folio/06-folio-invoice.md` | Core | Done (Inertia invoice page and PDF download) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Move charges, transfer, split lines | `docs/13-folio/07-move-charges.md` | Port | Done (posted moves, splits and scheduled-charge routing choices) — see [spec](specs/folio-moves-and-splits.md) |
| Manual folio and manual batches | `docs/13-folio/08-manual-folio.md` | Port | Done. Atomic manual batches, service dates, adjustments and settlement. See [manual folio](specs/manual-folio.md). |
| Folio test cases | `docs/13-folio/09-folio-test-cases.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Tax waivers (unit and group), line tax edits, collected-tax moves | `app/Actions/Folio/Waive*`, `*LineTax*`, `MoveCollectedTaxes.php` | Port | Done (waivers, add and remove line tax, collected-tax routing, moves and undo) — see [spec](specs/tax-waivers.md) |
| Opening balance and old folios | `app/Actions/Folio/*OpeningBalance*`, `*OldFolio*` | Port | Done (one amount and copy line by line) — see [spec](specs/opening-balances.md) |
| Void invoice and reopen | `app/Actions/Folio/VoidInvoiceAndReopen.php` | Core | Done (folio void and close/reopen, AR invoice voiding and reversal of the City ledger settlement) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) and [ar-invoices.md](specs/ar-invoices.md) |

## 14 Payments

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Payments, refunds, voids | `docs/14-payments/01-payments-and-refunds.md` | Core | Done — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Online payments and refunds (Curlec gateway, webhooks, retries, alerts) | `app/Actions/Payments/*Online*`, `ProcessCurlecEvent.php` | Core | Done (HTTP gateway interface, queued webhook processing, online refunds via `gateway_refunds`, missing keys shown in property settings) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Payment proof upload, accept, reject | `app/Actions/Payments/*PaymentProof*` | Port | Done. Portal upload and staff review for booking proofs and account slips. See [spec](specs/company-portal.md). |
| Held payments and folio credit refunds | `app/Actions/Payments/RefundHeldPayment.php`, `RefundFolioCredit.php` | Port | Done ([spec](specs/folio-credit-refunds.md)) |
| Security deposits | — | New (new suggested, phase 11) | Damage deposit hold and release |

## 15 City ledger (accounts receivable)

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Companies (bulk create, suspend, reactivate) | `docs/15-city-ledger/01-companies.md` | Port | Done (list, add sheet, Details/Billing/Credit/Rates/Payments tabs, suspend/reactivate, bulk CSV/XLSX import & create, `EnableCityLedger`; Portal and Statement follow) — see [city-ledger-companies.md](specs/city-ledger-companies.md) |
| AR invoices, credit notes | `docs/15-city-ledger/02-ar-invoices.md` | Port | Done (folio settlement, credit notes, void and reopen, PDFs, and daily journal postings) — see [ar-invoices.md](specs/ar-invoices.md) |
| AR payments and allocation | `docs/15-city-ledger/03-ar-payments.md` | Port | Done (record with a shared receipt series, allocate, reverse, void, reference warnings and receipt PDFs). See [ar-payments.md](specs/ar-payments.md). |
| Credit control and reports | `docs/15-city-ledger/04-credit-control-and-reports.md` | Port | Done (credit limits with audited override, exposure, AR ageing and company statements). See [credit-control.md](specs/credit-control.md). |
| Old-system balances | `docs/15-city-ledger/05-old-system-balances.md` | Port | Done (manual import of unpaid invoices and credit on account). See [old-system-balances.md](specs/old-system-balances.md). |
| Agent payment schedule and reminders | `docs/15-city-ledger/06-agent-payment-schedule.md` | Port | Done (agent bill, reminders, payments due report and manual release). See [agent-payment-schedule.md](specs/agent-payment-schedule.md) |

## 16 Registration

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Card fields | `docs/16-registration/01-card-fields.md` | Core | Done (online pre-check-in guest fields + Phase 2 encrypted ID uploads) — see [operations.md](specs/operations.md) |
| Terms documents and presets | `docs/16-registration/02-terms-documents-and-presets.md` | Core | Done (versioned house rules & checklist items per property) — see [operations.md](specs/operations.md) |
| Terms resolution and locales | `docs/16-registration/03-terms-resolution-and-locales.md` | Port | Done (named terms documents per unit type, `en`/`ms` versioned resolution across staff, guest, kiosk API and PDF with frozen snapshots and `guests.preferred_locale`) — see [terms-resolution-and-locales.md](specs/terms-resolution-and-locales.md) |
| Signing flow, PDF, void | `docs/16-registration/04-signing-flow.md` | Core | Done (signed expiring guest links, private PNG signature, frozen snapshot, staff void and signed PDF) — see [operations.md](specs/operations.md) |

## 17 Onboarding

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Account creation | `docs/17-onboarding/01-account-creation.md` | Core | Done. Self-service sign-up with verified email. See [onboarding](specs/onboarding.md). |
| Wizard steps | `docs/17-onboarding/02-wizard-steps.md` | Adapt | Done. Unit-first steps with saved progress, existing settings and optional channel planning. See [onboarding](specs/onboarding.md). |
| Go-live request, approve, reject | `docs/17-onboarding/03-go-live.md` | Port | Done. Admin approval opens the first business date. See [onboarding](specs/onboarding.md). |
| Engagement and admin board, reminders | `docs/17-onboarding/04-engagement-and-admin-board.md` | Port | Done. Stage board and 24-hour and 72-hour reminders. See [onboarding](specs/onboarding.md). |
| Partners | `docs/17-onboarding/05-partners.md` | Port | Done — see [platform and partners](specs/platform-and-partners.md) |
| Test drive | `docs/17-onboarding/06-test-drive.md` | Adapt | Done. Isolated booking, folio and arrival walkthrough. See [onboarding](specs/onboarding.md). |
| Migration from wastays (import setup, guests, stays, balances, replay) | `docs/17-onboarding/07-migration.md`, `docs/migration-plan/` | Out | Roommah customers start fresh |
| Owner setup link (create property for owner) | `docs/17-onboarding/01-account-creation.md` | Port | Done. First-owner invitation uses the staff invitation flow. See [onboarding](specs/onboarding.md). |

## 18 Front desk → Operations

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Check-in and check-out (walk-in, collect, refund, undo, early, overdue) | `docs/18-front-desk/01-check-in-and-check-out.md` | Adapt | Done (daily operations lists, check-in/check-out, undo check-in, and atomic early check-out with policy fees and refunds) — see [operations.md](specs/operations.md) and [front-desk-operations.md](specs/front-desk-operations.md) |
| Room and bed assignment, auto assign | `docs/18-front-desk/02-room-and-bed-assignment.md` | Core | Done (units only, no beds: per-night assignment/move, cross-type whole-stay move, auto-assign priority order on booking and check-in) — see [front-desk-operations.md](specs/front-desk-operations.md) |
| Stay view (calendar) | `docs/18-front-desk/03-stay-view.md` | Core | Done (multi-unit stay view calendar with grouping, filters, rates, occupancy footer) — see [operations.md](specs/operations.md) |
| Dashboard (tiles, todo, alerts, performance) | `docs/18-front-desk/04-dashboard.md`, `app/Services/Dashboard/` | Core | Done (business-date tiles, audit alert, 7-night occupancy, prioritized to-do list) — see [operations.md](specs/operations.md) |
| Group check-out | `docs/18-front-desk/05-group-check-out.md` | Port | Done (atomic collect, refund, add to Master with deposit refund, one payment for all, late-charge settle and Master settlement to City ledger) — see [front-desk-operations.md](specs/front-desk-operations.md) and [group-checkout-city-ledger.md](specs/group-checkout-city-ledger.md) |
| Dashboard performance | `docs/18-front-desk/06-dashboard-performance.md` | Port | Done. Occupancy, ADR, RevPAR, channel mix and lead time in a permission-gated tab. See [dashboard performance](specs/dashboard-performance.md). |
| Timeline editing (drag to move, extend) | `docs/18-front-desk/07-timeline-editing.md` | Core | Done (drag-to-move/resize with locks, availability check, rate-quote repricing, immutable posted lines) — see [operations.md](specs/operations.md) |
| Cancel units with refund, no-show, extend, move unit, policy fees | `app/Actions/FrontDesk/` | Core | Done (staff cancel with policy fee & credit refund, no-show with policy fee, plus existing timeline move/extend) — see [front-desk-operations.md](specs/front-desk-operations.md) |
| Check-out email | `app/Actions/FrontDesk/SendStayCheckOutEmail.php` | Core | Done (queued receipt email on payment & checkout) — see [operations.md](specs/operations.md) |

## 19 Housekeeping → Cleaning

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Room status board | `docs/19-housekeeping/01-room-status-board.md` | Adapt | Done (turnover board with departure/audit task creation, cleaner My tasks view, clean/inspect workflow) — see [operations.md](specs/operations.md) |
| Print and layout | `docs/19-housekeeping/02-print-and-layout.md` | Port | Done. Saved property columns, row selection and cleaner PDF/CSV downloads. See [cleaning-print-and-layout.md](specs/cleaning-print-and-layout.md). |
| Cleaning times, assign housekeeper | `docs/19-housekeeping/03-cleaning-times.md` | Core | Done (start/finish/inspect timestamps, cleaner assignment, priority, remarks, maintenance alerts) — see [operations.md](specs/operations.md) |
| Dorm beds | `docs/19-housekeeping/04-dorm-beds.md` | Port | Done — see [dorm-beds.md](specs/dorm-beds.md) |
| Do not disturb, maintenance flag, priority, remarks | `app/Actions/Housekeeping/` | Port | Done. Business-date unit flags and staff controls for turnover priority, maintenance and notes. See [cleaning flags](specs/cleaning-flags.md). |
| Cleaner mobile app with checklist and photos | — | New (new suggested, phase 11) | |

## 20 Night audit

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Business dates | `docs/20-night-audit/01-business-dates.md` | Adapt | Done (business dates + closed & auditing immutability) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Readiness panel | `docs/20-night-audit/02-readiness-panel.md` | Port | Done. In-place stay fixes, carried exception retry and dismissal, and package repricing. See [night-audit-readiness.md](specs/night-audit-readiness.md). |
| Audit run (post room charges, add-ons, missed nights, statuses) | `docs/20-night-audit/03-audit-run.md` | Adapt | Done (resumable steps: missed arrivals, overdue departures, nightly posting, dirty status, statistics, close) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Scheduling | `docs/20-night-audit/04-scheduling.md` | Core | Done (`night-audit:run` scheduled hourly) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |
| Statistics snapshot | `docs/20-night-audit/05-statistics.md` | Port | Done (`daily_statistics` + `daily_revenue`) — see [inventory-and-bookings.md](specs/inventory-and-bookings.md) |

## 21 Channels

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Connections and feature gate (Flag `ChannelManager`) | `docs/21-channels/01-connections-and-feature-gate.md` | Core | Done (Channex gateway interface, feature flag, OTA connections including Airbnb, missing keys shown in channel settings) — see [channels-locks-concierge.md](specs/channels-locks-concierge.md) |
| Mappings and capability | `docs/21-channels/02-mappings-and-capability.md` | Core | Done (queued structure sync + unit type/rate plan/OTA mappings) — see [channels-locks-concierge.md](specs/channels-locks-concierge.md) |
| Dorm strategies | `docs/21-channels/03-dorm-strategies.md` | Port | Done (`BedAsUnit`; `NativeDorm` gated pending staging verification) — see [dorm-beds.md](specs/dorm-beds.md) |
| ARI sync (availability, rates, restrictions) | `docs/21-channels/04-ari-sync.md` | Core | Done (outbox, coalesced debounced flush, 500-day full sync, 429/5xx backoff) — see [channels-locks-concierge.md](specs/channels-locks-concierge.md) |
| Booking ingestion (revisions, idempotent) | `docs/21-channels/05-booking-ingestion.md` | Core | Done (HMAC-SHA256 webhook, idempotent/out-of-order revisions, unassigned overbookings, immutable ledger repricing) — see [channels-locks-concierge.md](specs/channels-locks-concierge.md) |
| Staging verification | `docs/21-channels/06-staging-verification.md` | Core | Ready for staging credentials |
| Admin channels tab | `docs/21-channels/07-admin-channels-tab.md` | Done | [Spec](specs/admin-channels.md) |
| Owner channels page | `docs/21-channels/08-owner-channels-page.md` | Port | Done (self-serve Settings → Channels behind `channels.view`/`channels.manage`) — see [channels-locks-concierge.md](specs/channels-locks-concierge.md) |
| Certification | `docs/21-channels/09-certification.md` | Core | Done (live readiness & task-ID checklist including Airbnb) — see [channels-locks-concierge.md](specs/channels-locks-concierge.md) |
| OTA-collected payments, alerts, future booking import | `app/Actions/Channels/` | Core | Done (idempotent OTA-collected payments & channel alerts) — see [channels-locks-concierge.md](specs/channels-locks-concierge.md) |
| Airbnb channel (listing content, reviews, messages) | — | New (new suggested, phase 11) | Check what Channex supports for Airbnb |
| iCal import and export | — | New (new suggested, phase 11) | For hosts without a channel manager |

## 22 Reports

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Core reports | `docs/22-reports/01-core-reports.md` | Core | Done: Property-scoped reports and shared print view — see [reports-requests-group.md](specs/reports-requests-group.md) |
| Guest list and daily report | `docs/22-reports/02-guest-list-and-daily-report.md` | Port | Done: Arrivals, departures, in-house, checked out, daily revenue and daily charges — see [reports-requests-group.md](specs/reports-requests-group.md) |
| House status and items | `docs/22-reports/03-house-status-and-items.md` | Port | Done: House status for short-term rentals — see [reports-requests-group.md](specs/reports-requests-group.md) |
| History and forecast | `docs/22-reports/04-history-and-forecast.md` | Port | Done: Closed statistics and on-the-books forecast — see [reports-requests-group.md](specs/reports-requests-group.md) |
| Rooms on books | `docs/22-reports/05-rooms-on-books.md` | Port | Done — see [spec](specs/rooms-on-books.md) |
| Report charts | `docs/22-reports/06-report-charts.md` | Port | Done: SVG occupancy, forecast and revenue charts — see [reports-requests-group.md](specs/reports-requests-group.md) |
| Report layouts, PDF, spreadsheet export | `app/Services/Reports/Report*.php` | Port | Done: Filtered print views, audited PDF and spreadsheet-safe CSV |
| Police report and non-national guests | `app/Services/Reports/PoliceReport.php`, `NonNationalGuestsReport.php` | Core | Done (legal guest register + non-national guests with streaming CSV, formula-injection guard, property TZ, masked vs `reports.view-documents` decryption) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Tourism tax by unit | `app/Services/Reports/TourismTaxByUnit.php` | Core | Done (foreign-only posted tax ledger net of reversals, per-stay & per-unit summary, streaming CSV) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Occupancy, revenue, daily revenue, tax, payments, outstanding balance, deposit liability | `app/Services/Reports/` | Core | Done: Property reports with date filters and totals — see [reports-requests-group.md](specs/reports-requests-group.md) |
| Arrivals, departures, in-house, checked-out, booking changes, booking performance | `app/Services/Reports/` | Port | Done: Property reports with date filters — see [reports-requests-group.md](specs/reports-requests-group.md) |
| Activity log | `app/Services/Reports/ActivityLog.php` | Port | Done: Property events with date and event filters — see [reports-requests-group.md](specs/reports-requests-group.md) |
| Night-audit history and packet | `app/Services/Reports/NightAudit*.php` | Port | Done: Run history and closed-date statistics and revenue — see [reports-requests-group.md](specs/reports-requests-group.md) |
| Agent payments due | `app/Services/Reports/AgentPaymentsReport.php` | Port | Done. See [agent-payment-schedule.md](specs/agent-payment-schedule.md) |
| Meal counts, facility bookings, boat and transfer manifests | `app/Services/Reports/` | Port | Done. See [meal counts](specs/meals.md), [facility bookings](specs/facilities-and-events.md) and [boat and transfer manifests](specs/transportation.md#manifests). |
| Housekeeping log, tasks, items | `app/Services/Reports/Housekeeping*.php` | Port | Done: Cleaning task log and schedule — see [reports-requests-group.md](specs/reports-requests-group.md) |
| Identity export log | `app/Actions/Reports/LogIdentityExport.php` | Core | Done (`report.exported` audit log with zero document numbers stored) — see [owners-and-reports.md](specs/owners-and-reports.md) |

## 23 Company portal

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Company portal (book, cancel, payment slips, details) | `docs/23-company-portal/01-company-portal.md`, `app/Actions/Portal/` | Port | Done. Company logins, bookings, details, statements, and payment proofs. See [spec](specs/company-portal.md). |

## 24 Transportation and boats

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Overview and data model (Flag `Transportation`) | `docs/24-transportation/01-overview.md`, `02-data-model.md` | Port | Done. Roommah uses two property flags, Boats and Land transfers. See [transportation.md](specs/transportation.md) |
| Routes | `docs/24-transportation/03-routes.md` | Port | Done. Route defaults and boat timetables in Transportation settings |
| Fares | `docs/24-transportation/04-fares.md` | Port | Done. Transport charge items with catalogued child prices and taxes |
| Vehicles and crew | `docs/24-transportation/05-vehicles-crew.md` | Port | Done. Shared property lists for boats and road transfers |
| Legs (per-stay trips, charges) | `docs/24-transportation/06-legs.md` | Port | Done. Stay Transport page and linked folio add-ons |
| Runs | `docs/24-transportation/07-runs.md` | Port | Done. Daily sailings, van runs and vehicle jobs |
| Boat trips board, departures, sailings | `docs/24-transportation/08-boat-trips-board.md`, `app/Actions/Boats/` | Port | Done. Daily dispatch and booking moves |
| Transfers page | `docs/24-transportation/09-transfers-page.md`, `app/Actions/Transfers/` | Port | Done. Assign vans and drivers and review time overlaps |
| Manifests | `docs/24-transportation/10-manifests.md` | Port | Done. CSV and PDF from the two boards |

## 25 Guest requests

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Guest requests (open, assign, start, resolve, reopen, cancel) | `docs/25-guest-requests/01-guest-requests.md` | Port | Done: Staff queue and signed guest intake, with assignment and transition history — see [reports-requests-group.md](specs/reports-requests-group.md) |

## 26 Accounting

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Daily journal push (Bukku, Flag `AccountingIntegration`) | `docs/26-accounting/01-daily-journal.md` | Port | Done. Missing configuration is shown in accounting settings. See [spec](specs/commissions-einvoice-accounting.md) |
| Company billing sync and reconcile | `docs/26-accounting/02-company-billing.md` | Port | Done. See [spec](specs/company-billing-sync.md) |
| Account mappings, connection test | `app/Actions/Accounting/` | Port | Done. See [spec](specs/commissions-einvoice-accounting.md) |

## 27 Door locks

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| TTLock integration: passcodes, cards, unlock, health, clock (Flag `DoorLocks`) | `docs/27-door-locks/01-ttlock-integration.md` | Core | Done (TTLock HTTP gateway, per-unit locks, timed encrypted passcodes at check-in or pre-arrival, revoke on checkout/cancel/move, audited staff reveal, check-in email & guest page delivery, missing keys shown in door lock settings; IC cards deferred) — see [channels-locks-concierge.md](specs/channels-locks-concierge.md) |
| Keyport (eLock card encoder agent) | `docs/27-door-locks/02-keyport.md`, `../estatell-keyport/` | Port | Done (server half only: pairing codes, `keyport:agent` API tokens, `/api/keyport/v1/*` claim/result/unpair endpoints, leases and sweeping; Keyport agent app deferred per Decision 106) — see [elock-keyport.md](specs/elock-keyport.md) |
| eLock locks | `app/Actions/DoorLocks/*ElockLock*` | Port | Done (server side: `door_locks.provider`, RF57 lock numbers, unit links, check-in card queueing, stay card jobs and per-provider gating) — see [elock-keyport.md](specs/elock-keyport.md) |

## 28 API access

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| API tokens | `docs/28-api-access/01-api-tokens.md` | Port | Done — staff kiosk credentials, admin AI connection tokens and scoped bearer middleware. See [api-access.md](specs/api-access.md) |
| Kiosks (pairing, settings, revoke) | `docs/28-api-access/02-kiosks.md` | Port | Done — flag `kiosks`, 10-min one-use pairing codes, settings and device/token revocation. See [kiosks.md](specs/kiosks.md) |
| Kiosk check-in endpoints | `docs/28-api-access/03-kiosk-check-in-endpoints.md` | Port | Done — reference & signed QR lookup, shared lockout, early arrivals found with `check_in_open: false` (ID, guest details and card signing allowed; check-in waits for arrival), nationality prompt before check-in. See [kiosks.md](specs/kiosks.md) |
| Booking engine microsite client | `docs/28-api-access/04-booking-engine-microsite.md` | Port | Done — see [booking-engine.md](specs/booking-engine.md) |
| Kiosk signing, check-in and keys | `docs/28-api-access/05-kiosk-signing-check-in-and-keys.md` | Port | Done (PIN-only) — registration card signing, eligibility, 30-min same-device room/PIN access, check-out & walk-in holds. See [kiosks.md](specs/kiosks.md) |
| Idempotency keys for API writes | `app/Actions/ApiAccess/StoreIdempotentResponse.php` | Core | Done — transactional replay and `409` for changed input. See [api-access.md](specs/api-access.md) |

## 29 Booking engine (direct bookings)

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Overview (Flag `BookingEngine`) | `docs/29-booking-engine/01-overview.md` | Port | Done — see [booking-engine.md](specs/booking-engine.md) |
| API | `docs/29-booking-engine/02-api.md` | Port | Done — see [booking-engine.md](specs/booking-engine.md) |
| Checkout and hold | `docs/29-booking-engine/03-checkout-and-hold.md` | Port | Done (Multiple units per hold. Shared dates and atomic unit allocation) — see [booking-engine.md](specs/booking-engine.md) |
| Payment | `docs/29-booking-engine/04-payment.md` | Port | Done (One Curlec charge per basket, allocated to the unit folios) — see [booking-engine.md](specs/booking-engine.md) |
| Cancel and refund | `docs/29-booking-engine/05-cancel-and-refund.md` | Port | Done (Saved fixed or percentage tiers. One refund per guest cancellation, allocated to the unit folios) — see [booking-engine.md](specs/booking-engine.md) |
| Content registries (amenities, nearby places) | `docs/29-booking-engine/06-content-registries.md` | Port | Done (Shared amenities and moderated nearby places with property selections) — see [booking-engine.md](specs/booking-engine.md) |
| Settings and permissions | `docs/29-booking-engine/07-settings-and-permissions.md` | Port | Done — see [booking-engine.md](specs/booking-engine.md) |
| Microsite (templates, design, SEO, publish) | `docs/29-booking-engine/08-microsite.md` | Port | Done (Published sites include galleries and amenities for sellable unit types) — see [booking-engine.md](specs/booking-engine.md) |
| API-only mode | `docs/29-booking-engine/09-api-only-mode.md` | Port | Done — see [booking-engine.md](specs/booking-engine.md) |
| Local dev microsite | `docs/29-booking-engine/10-local-dev-microsite.md` | Port | Done — see [booking-engine.md](specs/booking-engine.md) |

## 30 Commission fees

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Overview | `docs/30-commission-fees/01-overview.md` | Port | Done. Platform fee on direct and channel bookings. See [commissions](specs/commissions-einvoice-accounting.md). |
| Commission rules and periods | `docs/30-commission-fees/02-commission-rules.md` | Port | Done. See [spec](specs/commissions-einvoice-accounting.md) |
| Ledger | `docs/30-commission-fees/03-ledger.md` | Port | Done. See [spec](specs/commissions-einvoice-accounting.md) |
| Payout vouchers | `docs/30-commission-fees/04-payout-vouchers.md` | Port | Done. See [spec](specs/commissions-einvoice-accounting.md) |
| Platform pages | `docs/30-commission-fees/05-platform-pages.md` | Port | Done. See [spec](specs/commissions-einvoice-accounting.md) |
| Property payouts | `docs/30-commission-fees/06-property-payouts.md` | Port | Done. See [spec](specs/commissions-einvoice-accounting.md) |

## 30 Concierge (guest app)

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Concierge (Flag `Concierge`): stay link, welcome, Wi-Fi, getting here, guidelines, FAQ, info topics, contacts, hero image | `docs/30-concierge/01-overview.md` | Core | Done (Phase 3b signed guest stay page at `/guest/{code}/stays/{stay}`: stay details, door code, encrypted Wi-Fi, house rules, check-out time, folio balance, Concierge settings) — see [channels-locks-concierge.md](specs/channels-locks-concierge.md) |
| In-stay payment, check-in, check-out request, refund request, e-invoice request | `app/Actions/Concierge/` | Done | [Spec](specs/channels-locks-concierge.md) |
| Walk-in booking and quotes | `app/Actions/Concierge/*WalkIn*`, `*Quote*` | Done | [Spec](specs/concierge-booking.md) |

Concierge keeps vendor offers and marketplace copy off guest pages. The optional assistant follows section 35. Eligible checked-out guests may request a MyInvois e-invoice.

## 31 E-invoice

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| LHDN MyInvois (Flag `EInvoicing`): submit, cancel, credit note, monthly consolidation, status refresh, email | `docs/31-einvoice/01-lhdn-myinvois.md` | Port | Done. Missing configuration is shown in e-invoicing settings. Sandbox verification pending. See [spec](specs/commissions-einvoice-accounting.md) |

## 32 Webhooks

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Outgoing webhooks (endpoints, secrets, retries, auto-disable, test) | `docs/32-webhooks/01-outgoing-webhooks.md` | Port | Done. The AI assistant supplies the live escalation producer. See [spec](specs/outgoing-webhooks.md) |

## 33 Facilities and events

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Facilities overview (Flag `Facilities`) | `docs/33-facilities/01-overview.md` | Port | Done (property feature flag, 404 gating, permissions) — see [facilities-and-events.md](specs/facilities-and-events.md) |
| Facility settings | `docs/33-facilities/02-facility-settings.md` | Port | Done (Settings › Facilities and Settings › Activities, linked charge item, taxes, sessions, reorder, kind move) — see [facilities-and-events.md](specs/facilities-and-events.md) |
| Events and event folios | `docs/33-facilities/03-events-and-event-folios.md` | Port | Done (events, event folios, City ledger settlement, finance report inclusion; event e-invoices; booking summary print deferred) — see [facilities-and-events.md](specs/facilities-and-events.md) |
| Facility bookings | `docs/33-facilities/04-facility-bookings.md` | Port | Done (stay & event bookings, clash/capacity check, private bookings, quoting, posting, night audit, cancellation reversals) — see [facilities-and-events.md](specs/facilities-and-events.md) |
| Timeline and report | `docs/33-facilities/05-timeline-and-report.md` | Port | Done (Calendar Facilities section and Reports › Activities & facilities) — see [facilities-and-events.md](specs/facilities-and-events.md) |
| Guides and boats | `docs/33-facilities/06-guides-and-boats.md` | Port | Done (`facility_guides`, `facility_boats`, `facility_slot_crews` under Settings › Activities, independent of Transportation vessels) — see [facilities-and-events.md](specs/facilities-and-events.md) |
| Activities and tours | `docs/33-facilities/07-activities.md` | Port | Done (Activity Calendar run sheet, participant breakdown and crew pickers; Monday to Sunday week board; package-activity tour links deferred) — see [facilities-and-events.md](specs/facilities-and-events.md) |

## 33 POS (outlets)

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Outlets and postings | `docs/33-pos/01-outlets-and-postings.md` | Port | |
| Meal check-in | `docs/33-pos/02-meal-check-in.md` | Port | |
| POS API | `docs/33-pos/03-pos-api.md` | Port | |
| Loyverse integration | `docs/33-pos/04-loyverse-integration.md` | Port | Doc only; not found in the reference product code |

## 34 Native POS

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Overview (Flag `Pos`) | `docs/34-native-pos/01-overview.md` | Port | Restaurant feature |
| Menu catalogue, modifiers, combos, schedules | `docs/34-native-pos/02-menu-catalog.md` | Port | |
| Floors, tables and orders | `docs/34-native-pos/03-floors-and-orders.md` | Port | |
| Tax, checkout and PMS posting | `docs/34-native-pos/04-tax-checkout-and-pms.md` | Port | |
| Shifts, audit and e-invoice | `docs/34-native-pos/05-shifts-audit-and-einvoice.md` | Port | |
| Kitchen KDS and QR ordering | `docs/34-native-pos/06-kitchen-kds-and-qr.md` | Port | |
| Inventory and recipes | `docs/34-native-pos/07-inventory-and-recipes.md` | Port | |
| Posport hardware bridge | `docs/34-native-pos/08-posport-hardware-bridge.md` | Port | |
| UI and build plan | `docs/34-native-pos/09-ui-and-build-plan.md` | Port | |
| POS follow-up | `docs/34-native-pos/10-pos-follow-up.md` | Port | |
| POS completion waves | `docs/34-native-pos/11-pos-completion-waves.md` | Port | |

## 35 AI assistant

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Overview (Flag `AiAssistant`) | `docs/35-ai-assistant/01-overview.md` | Port | Done (feature flag, scopes, OpenAI keys, connections and settings) — see [ai-assistant.md](specs/ai-assistant.md) |
| Agent and tools | `docs/35-ai-assistant/02-agent-and-tools.md` | Port | Done (Responses loop, scoped tools, quotes and guest request confirmation) — see [ai-assistant.md](specs/ai-assistant.md) |
| Places and routes | `docs/35-ai-assistant/03-places-and-routes.md` | Port | Done (concierge, booking website, staff helper, Chat API and browser-bound quote checkout) — see [ai-assistant.md](specs/ai-assistant.md) |
| Usage and cost (keys, monthly cap, warnings) | `docs/35-ai-assistant/04-usage-and-cost.md` | Port | Done (usage, caps, warnings, failed keys and booked-turn attribution) — see [ai-assistant.md](specs/ai-assistant.md) |
| Eval | `docs/35-ai-assistant/05-eval.md` | Port | Done (manual `ai:eval` command) — see [ai-assistant.md](specs/ai-assistant.md) |
| Contacts | `docs/35-ai-assistant/06-contacts.md` | Port | Done (directory, explicit guest links, merge repointing and retention) — see [ai-assistant.md](specs/ai-assistant.md) |
| Threads, handover to staff, escalation | `app/Actions/AiAssistant/` | Port | Done (transcripts, webhooks, staff resolve and close, quiet closure and text retention) — see [ai-assistant.md](specs/ai-assistant.md) |

## 36 Unit owners

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Overview (Flag `UnitOwners`) | `docs/36-unit-owners/01-overview.md` | Core | Done (central for management companies; enabled by default) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Data model (owners, contracts, shares) | `docs/36-unit-owners/02-data-model.md` | Core | Done (owners, non-overlapping periods, 100% co-owner shares, encrypted bank accounts) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Staff pages | `docs/36-unit-owners/03-staff-pages.md` | Core | Done (`Settings/UnitOwners.tsx`, `UnitOwnerConfiguration.tsx`, audited bank reveal) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Owner portal (login, link invitation, amounts visible) | `docs/36-unit-owners/04-owner-portal.md` | Core | Done (separate owner logins with 2FA/device OTP, 404 isolation, zero guest PII) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Build plan | `docs/36-unit-owners/05-build-plan.md` | Core | Done — see [owners-and-reports.md](specs/owners-and-reports.md) |

## 37 Owner statements

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Overview | `docs/37-owner-statements/01-overview.md` | Core | Done — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Calculation (revenue base, shares, OTA commission, costs) | `docs/37-owner-statements/02-calculation.md` | Core | Done (ported with the source test values, ledger-only, negative results signed, 12-month forecast) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Data model | `docs/37-owner-statements/03-data-model.md` | Core | Done (Postgres-enforced immutable statements & payouts, `nextPropertySequence`) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Staff pages, issue one or all | `docs/37-owner-statements/04-staff-pages.md` | Core | Done (issue, issue-all, reissue, archive, idempotent payouts) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Owner portal statements and PDF | `docs/37-owner-statements/05-owner-portal.md` | Core | Done (Inertia portal statements, 12-month forecast, statement PDFs and payout vouchers) — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Property costs (create, stop, archive) and cost dashboard | `app/Actions/OwnerStatements/*PropertyCost*` | Core | Done — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Build plan | `docs/37-owner-statements/06-build-plan.md` | Core | Done — see [owners-and-reports.md](specs/owners-and-reports.md) |
| Free Stay rule | the reference product PR 311 | Port | Done: RM0 owner-use and complimentary stay lines with attributed expenses and occupied nights — see [reports-requests-group.md](specs/reports-requests-group.md) |

## Account and security (no module doc)

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Login, register, password reset, two-factor | `app/Actions/Fortify/` | Core | Done (fixed-brand authentication pages, password reset, TOTP 2FA) — see [account-security.md](specs/account-security.md) |
| Sign-in sessions, log out other devices, trust device | `app/Actions/Account/` | Port | Done (sessions, sign out other devices, trusted device list and forget) — see [spec](specs/sign-in-sessions.md) |
| Set own password | `app/Actions/Account/SetOwnPassword.php` | Core | Done. Account password form replaces the current password and clears temporary credentials. See [password tests](../tests/feature/access/passwords_test.go) and [partner credential tests](../tests/feature/partners/partner_management_test.go). |

## Kiosk (in the reference product)

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Kiosk check-in, check-out, walk-in, identity, sign card, register card, pre-check-in token (Flag `Kiosks`) | `app/Actions/Kiosk/` | Port | Done (server side, PIN-only; IC cards and kiosk client deferred). See [kiosks.md](specs/kiosks.md) |
| Online pre-check-in (ID, signature, PIN before arrival) | `app/Actions/Kiosk/IssueBookingPreCheckInToken.php` | Core | Done. Signed pre-check-in link for ID and signature, with timed pre-arrival PINs on configured locks. See [operations](specs/operations.md) and [door locks](specs/channels-locks-concierge.md). |

## Sibling apps

| App | Features | Scope | Note |
| --- | --- | --- | --- |
| `estatell-kiosk` (Rust, Tauri, Leptos) | Locked kiosk window, guest check-in, walk-in and check-out flow, ID reader (Sinosecu KR100), card dispenser (CRT-591), staff pairing, three languages, nationality picker | Port | Only if Roommah sells lobby kiosks |
| `estatell-keyport` (Go) | Front-desk agent, claims card jobs over HTTPS, writes eLock cards over USB, SQLite journal, local setup page | Port | Only for card locks |
| `elock-dock` (Go) | Local eLock manager: rooms, stays, cards, special cards, operators, cardholders, consumption ledger, reports, backup, legacy import | Port | Standalone tool; reference only |

## Cross-cutting

| Feature | Reference | Scope | Note |
| --- | --- | --- | --- |
| Soft delete rules | `docs/soft-delete.md` | Core | Done. Transportation and Facilities settings archive unused items and retain history. See [settings-archives.md](specs/settings-archives.md). |
| Routing (property code in URLs) | `docs/routing.md` | Core | Done. Staff routes scope access by property code and return 404 across properties. See the [property access guard](../guards/property.go) and [access tests](../tests/feature/access/auth_test.go). |
| Design system | `DESIGN.md`, `docs/design-system.md` | Core | Done. Local Geist fonts, themed components, and permission-filtered sidebar and property switcher. See [DESIGN.md](../DESIGN.md) and [navigation tests](../tests/feature/group/group_scope_test.go). |
| Deployment and demo environment | `docs/deployment/` | Core | |
| Scheduled jobs and commands (about 23 jobs, 17 commands) | `app/Jobs/`, `app/Console/` | Port | Done for all built modules (added daily identity scan purge, mail log pruning, staff notification pruning, and booking hold guest-detail purging; Wastays commands, POS low-stock, external microsite client CLI, ChannelRemovalJob, and PHP-only commands documented as N/A or deferred) — see [scheduled-jobs-and-commands.md](specs/scheduled-jobs-and-commands.md) |
| Activity log (audit diffs) | `app/Services/Reports/ActivityLog.php` | Core | Done. Property-scoped audit trail and reports, including diffs for settings changes. See [foundation](specs/foundation.md) and [reports](specs/reports-requests-group.md). |

## the reference product code folders

Every action folder in `app/Actions/` maps to a section above. Use it to find the code behind a feature.

| the reference product folder | Section |
| --- | --- |
| `app/Actions/Account/`, `app/Actions/Fortify/` | Account and security |
| `app/Actions/Accounting/` | 26 Accounting |
| `app/Actions/AiAssistant/` | 35 AI assistant |
| `app/Actions/ApiAccess/` | 28 API access |
| `app/Actions/Boats/`, `app/Actions/Transfers/`, `app/Actions/Transportation/` | 24 Transportation and boats |
| `app/Actions/BookingEngine/` | 29 Booking engine |
| `app/Actions/Catalogues/` | 06 Catalogues |
| `app/Actions/Channels/` | 21 Channels |
| `app/Actions/CityLedger/` | 15 City ledger |
| `app/Actions/Commissions/` | 30 Commission fees |
| `app/Actions/Concierge/` | 30 Concierge |
| `app/Actions/DoorLocks/` | 27 Door locks |
| `app/Actions/EInvoice/` | 31 E-invoice |
| `app/Actions/Events/`, `app/Actions/Facilities/` | 33 Facilities and events |
| `app/Actions/Folio/` | 13 Folio |
| `app/Actions/FrontDesk/` | 18 Front desk → Operations |
| `app/Actions/GuestRequests/` | 25 Guest requests |
| `app/Actions/Guests/` | 11 Guests |
| `app/Actions/Housekeeping/` | 19 Housekeeping → Cleaning |
| `app/Actions/Kiosk/` | Kiosk (in the reference product) |
| `app/Actions/Meals/` | 07 Meals |
| `app/Actions/NightAudit/` | 20 Night audit |
| `app/Actions/Notifications/` | 04 Notifications |
| `app/Actions/Onboarding/` | 17 Onboarding |
| `app/Actions/OwnerStatements/` | 37 Owner statements |
| `app/Actions/Packages/` | 09 Packages |
| `app/Actions/Payments/` | 14 Payments |
| `app/Actions/Platform/` | 01 Platform |
| `app/Actions/Portal/` | 23 Company portal |
| `app/Actions/Pos/` | 33 POS and 34 Native POS |
| `app/Actions/Property/` | 02 Property |
| `app/Actions/Rates/` | 08 Rates |
| `app/Actions/Registration/` | 16 Registration |
| `app/Actions/Reports/` | 22 Reports |
| `app/Actions/Reservations/` | 12 Reservations |
| `app/Actions/Rooms/` | 05 Rooms → Units |
| `app/Actions/Staff/` | 03 Staff |
| `app/Actions/UnitOwners/` | 36 Unit owners |
| `app/Actions/Webhooks/` | 32 Webhooks |

Read-only service folders with no action folder: `app/Services/Availability/` (10), `Dashboard/` (18), `Group/` (03 group mode), `Landing/` (01), `StayView/` (18), `Keyport/` (27).

## Short-term-rental features not in the reference product

To confirm with the user. None of these exist in the reference product.

| Feature | Why |
| --- | --- |
| Airbnb channel content, reviews and messages | Airbnb is the main channel |
| iCal import and export | Hosts without a channel manager |
| Security deposits | Damage cover |
| Cleaner mobile app with checklists and photos | Turnovers are the main daily work |
| Automated guest messages (booking, pre-arrival, check-out) | No front desk |
| Unified guest inbox across channels | Hosts answer guests on many OTAs |
| Dynamic pricing or a pricing-tool integration | Common for rentals |
| Owner booking blocks from the owner portal | Owners use their own units |
| Maintenance and expense tracking per unit with receipts | Feeds owner statements |
| Monthly or long stays (mid-term rentals) | Common in serviced apartments |
