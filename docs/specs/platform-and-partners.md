# Platform and partners

**Scope:** Core, Port, Adapt

**Status:** Building

## Reference

Paths are relative to the read-only reference repository.

| Area | Behaviour | Expected results |
| --- | --- | --- |
| Platform administration | `docs/01-platform/01-platform-admins.md`, `02-platform-settings.md`, `03-feature-flags.md`, `05-admin-properties.md`, `07-sign-in-log.md`, `10-admin-dashboard.md` | `tests/Feature/Admin/PlatformSettingsTest.php`, `AdminDashboardTest.php`, `tests/Feature/Account/SignInLogTest.php` |
| Support access | `docs/01-platform/04-impersonation.md`, `app/Actions/Platform/NotifySupportMoneyCorrection.php` | `tests/Feature/Platform/ImpersonationTest.php` |
| Partners and onboarding | `docs/17-onboarding/05-partners.md`, `docs/03-staff/03-temp-passwords.md`, `app/Actions/Platform/*Partner*` | `tests/Feature/Admin/{AdminPartners,PartnerCreateProperties,MovePropertyToPartner}Test.php`, `tests/Feature/Partner/{PartnerInvitation,PartnerProperties,PartnerPortal}Test.php`, `tests/Feature/Staff/{TemporaryPassword,ExportTemporaryPasswords}Test.php` |
| Demo | `docs/01-platform/06-demo-properties.md` | `tests/Feature/Seeders/DemoSeederTest.php` |
| Enquiries and OTA onboarding | `docs/01-platform/08-contact-enquiries.md`, `docs/17-onboarding/02-wizard-steps.md` | `tests/Feature/Platform/ContactEnquiryTest.php` |
| Public pages | `app/Services/Landing/ServicePages.php` | Public page routes, enquiry navigation and host copy |
| Property extras | `docs/02-property/{01-properties,03-seed-property-defaults,04-age-groups,05-printing-settings}.md` | `tests/Feature/Property/{AgeGroup,PrintSettings}Test.php`, `tests/Feature/Onboarding/{ChangePropertyCountry,ChangePropertyCountryAfterSetup}Test.php` |

## Existing behaviour

Platform admin access, settings and property feature overrides already have tests in `tests/feature/platform/`. Property creation and seeding, code counters and reversible suspension already have tests in `tests/feature/settings/property_settings_test.go`. Access, staff invitations and roles, property groups, and self-service onboarding build on [foundation](foundation.md), [account security](account-security.md), and [onboarding](onboarding.md). Suspension already gates staff access, signed guest links and Channex ARI. Booking availability and direct outbound channel operations need coverage through their own entry points.

## Behaviour

1. Platform admins use `/admin` for operational counts, trends and links, `/admin/properties` for the searchable property directory, and `/admin/sign-in-log` to review sign-in attempts. The directory supports status, type and partner filters. Suspension preserves the previous property status and prevents staff, public bookings, guest-link access and outbound channel updates until reactivation. Sign-in results are retained for 90 days with account, encrypted IP and a derived device description. Passwords, verification codes and unknown email addresses stay out of the log.
2. An active platform admin starts support access for an active staff member in one property with a required reason. The session expires after 30 minutes. A banner identifies the session and provides one-click exit. The audit trail records the real admin, target, property and reason for the session and actions taken in it. Account credentials, email, 2FA, payout accounts, API tokens and nested sessions are blocked. The owner receives an email after the session ends. An allowed refund or void immediately sends an in-app notice with amount, folio and the admin's reason, and each correction appears in the session-end email. Keep refunds and voids subject to the owner's support money setting.
3. Admins invite partners, control bulk property creation and move properties between direct and a partner. The destination issues the next property code while the internal property ID remains stable. Partner views and writes use the authenticated partner ID. An active signup code attributes registrations even if bulk creation is off. Temporary owner passwords have a bounded lifetime, are returned once as a no-store download, and force a password change. Store only the password hash and expiry and audit the export without credentials.
4. A separate demo deployment uses its own database, storage, cache, and mail configuration. The demo seeder uses property, booking, ledger, owner statement, turnover and guest request actions to build two properties in one group. An operator resets the demo manually with `migrate:fresh --seeder=demo`. Night audit continues on the ordinary schedule between resets. See [demo deployment](../production.md#demo-environment).
5. `/contact` accepts a host enquiry with a honeypot and a limit of five submissions per minute per IP. It saves the enquiry before queuing admin mail. Admins can review submissions and move them between New, Contacted and Closed. The OTA checklist uses the existing onboarding channel rows for Requested, Connected in Channex and Verified. A platform admin can mark a connected item processed. Host notes and verification metadata stay in that row.
6. The public homepage uses fixed ink blue, cobalt and linen independently of saved app appearance. The homepage header starts over the hero and becomes a full-width linen bar on scroll. The header and footer use the custom Roommah wordmark. The shared browser and home-screen icons use its R. The hero, content sections and footer share a reduced-motion-aware entrance. Section actions follow the section layout, with the enquiry submit aligned to the right. The page includes featured workflows, the interactive product tour, supported capabilities, pricing and the enquiry form. The former `/features`, `/pricing` and `/contact` GET routes redirect to their respective sections. `POST /contact` keeps its validation and rate limit and redirects successful enquiries to the homepage form with confirmation. Pricing directs visitors to the form while plans are being prepared.
7. Property settings expose age groups and print headers and prefixes. Age ranges are inclusive and cannot overlap. Printed documents use the property's configured header and new document numbers use the configured prefix without altering prior numbers. Country, currency and time zone changes are available in onboarding, with confirmation and an inventory of affected setup when changes will reset country-bound presets. The change is atomic, and live property currency and closed ledger data are immutable.

## Admin workspace

Platform admin pages share a floating panel with a grouped sidebar that collapses to an icon rail (the choice is kept per browser, and each icon shows a tooltip with its page name). The sidebar and the active item follow the colour theme. Each page has a title with a short description. Breadcrumbs link back to the dashboard and parent section. Search opens with a button or Cmd/Ctrl+K and finds permitted pages or searches the property directory by name or code. The top bar holds the sidebar toggle, breadcrumbs, search and the display mode button, which cycles Light, Dark and System. On small screens, the menu opens the same permitted destinations. The dashboard opens with tasks that need attention, shown only when there are any. Four linked tiles follow: total, live and awaiting-approval properties and this month's sign-ups. The six-month growth chart sits beside a property status donut whose rows open the filtered directory. Recent properties and a finance card (next payout and commission revenue) follow. Each task opens the work it describes.

## Data and verification

Use typed status columns, `property_id` on property tables, scoped partner reads, and the existing activity log for auditing. Platform-only tables include sign-ins, partners and enquiries. Migrations start at `2026_12_06_000035`. Backfill any new permissions for existing properties. Use existing decimal amounts for monetary notices and dashboard totals.

Add HTTP coverage in `tests/feature/admin`, `tests/feature/partners` and `tests/feature/pages`. Cover admin isolation, suspension across entry points, sign-in retention and redaction, support expiry and action attribution, correction delivery, cross-partner isolation, one-time password issuance, demo seeding, contact throttling, OTA processing, and the property settings rules. Keep the existing platform and settings tests in their current packages.
