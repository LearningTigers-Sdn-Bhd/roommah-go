# Phase 1: Foundation

**Scope:** Core (modules 01, 02, 03, 06, plus accounts and activity log in [features.md](../features.md))
**Status:** Building

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs:
  - `docs/01-platform/01-platform-admins.md`, `02-platform-settings.md`, `03-feature-flags.md`, `05-admin-properties.md`
  - `docs/02-property/01-properties.md`, `02-property-settings.md`, `03-seed-property-defaults.md`
  - `docs/03-staff/01-staff-and-invitations.md`, `02-roles-and-permissions.md`, `04-property-groups.md`
  - `docs/06-catalogues/01-transaction-codes.md`, `02-charge-items.md`, `03-taxes.md`, `04-payment-methods.md`, `06-room-revenue.md`, `08-code-rename.md`
  - `docs/routing.md`, `docs/soft-delete.md`
- Tests (the expected results):
  - `tests/Feature/Platform/PlatformAdminTest.php`, `PlatformSettingsTest.php`, `FeatureFlagsTest.php`
  - `tests/Feature/Property/SeedPropertyDefaultsTest.php`, `PropertySettingsTest.php`
  - `tests/Feature/Staff/StaffInvitationTest.php`, `RolePermissionTest.php`, `PropertyGroupAccessTest.php`
  - `tests/Feature/Catalogues/TransactionCodeTest.php`, `ChargeItemTest.php`, `PaymentMethodTest.php`, `TaxTest.php`

## What changes for short-term rentals

- Domain terms are **unit**, **unit type**, and **unit revenue policies** (replacing room, room type, and room revenue).
- Default roles adapt hotel labels for short-term rentals while keeping Estatell's permission model: `owner`, `manager`, `operations` (front desk), `cleaning` (housekeeping), `finance`.
- Property types focus on short-term rentals (`homestay`, `serviced_apartment`, `vacation_rental`, `villa`, `hotel`).
- Feature flags use Laravel for Go's native `go.laravel.com/feature` package (database store, scoped to `property:{id}`) instead of `laravel/pennant`.
- Password reset uses Laravel for Go's native `auth.SendResetLink` / `auth.ResetPassword`. Two-factor TOTP requires an external TOTP dependency (which needs user approval per `AGENTS.md`), so TOTP is deferred and recorded in `docs/decisions.md`.

## Behaviour

1. **Platform admins & settings (`/admin/...`):**
   - Users with `is_admin = true` (and `property_id IS NULL`) sign in at `/login` and land on `/admin/properties`. Non-admins receive `404` on all `/admin/...` routes.
   - Admins edit single-row typed `platform_settings`, create/suspend/reactivate properties (issuing sequential `RM1101+` codes from `property_code_counters`), manage property groups, and toggle per-property feature flags (`channel-manager`, `door-locks`, `booking-engine`, `e-invoicing`, `accounting-integration`). Every admin write writes an `activity_logs` row.
2. **Accounts:**
   - Guests can request a password reset email (`/forgot-password`) and reset via tokenized link (`/reset-password/{token}`).
   - Authenticated users can change their own password at `/account/password`.
   - Deactivated users cannot log in and are logged out automatically on their next request by `LogoutDeactivatedUsers`.
3. **Properties & seed defaults:**
   - `IssuePropertyCode` atomically increments `property_code_counters` starting at `1101`.
   - `SeedPropertyDefaults` is idempotent and seeds `property_settings`, default roles/permissions, system `transaction_codes`, starter `charge_items`, Malaysia tax presets (SST 8%, Tourism Tax RM 10 disabled until confirmed), starter `payment_methods`, and `unit_revenue_policies`.
   - Staff with `settings.manage` edit property profile and general settings at `/p/{code}/settings/property`.
4. **Staff, roles, permissions, and property groups:**
   - Staff access to `/p/{code}/...` requires an active `property_memberships` row for that property (returning `404` otherwise). Roles are scoped strictly per property and never leak across properties.
   - Staff with `staff.manage` invite colleagues by email (7-day SHA-256 hashed token, emailed link), revoke invitations, deactivate/reactivate staff (protecting self and the last active Owner), change roles, and grant cross-property access within the same property group.
   - Owners (`roles.manage`) can create custom roles and edit non-owner role permissions; the Owner role is locked.
5. **Catalogues (`/p/{code}/settings/catalogues`):**
   - System transaction codes cannot be deleted; renaming or recoding records a row in `transaction_code_versions`.
   - Charge items each own a unique transaction code; deactivating an item deactivates its code (settings items are never deleted).
   - Taxes link to transaction codes via `tax_transaction_codes` and can be toggled enabled/disabled.
   - Payment methods each own a payment transaction code, enforce surcharge rules (`none`, `fixed`, `percent <= 100`), and are deactivated rather than deleted.

## Rules

- `users`: CHECK `not (is_admin and property_id is not null)` and CHECK `not (is_admin and deactivated_at is not null)`.
- `platform_settings`: single-row table with CHECK `id = 1`.
- `property_code_counters`: atomic `INSERT ... ON CONFLICT (prefix) DO UPDATE SET last_number = last_number + 1 RETURNING last_number`, starting at `1101`.
- `staff_invitations`: `token_hash` is SHA-256 hex of the random plain token; partial unique index on `(property_id, email) WHERE accepted_at IS NULL AND revoked_at IS NULL`; CHECK `email = lower(email)`.
- `roles`: Owner role (`default_role = 'owner'`) always holds every permission and cannot be modified; a property must always retain at least one active Owner membership.
- `charge_items`: CHECK `not auto_add or default_amount is not null` and CHECK `default_amount is not null or allow_override`.
- `payment_methods`: `fixed` and `percent` surcharges require positive `surcharge_value` (`<= 100` for percent) and an active `surcharge_charge_item_id` from the same property.
- `activity_logs`: immutable audit entries (`jsonb` allowed per `AGENTS.md` for audit diffs).

## Data

| Table | Purpose | Architecture rules |
| --- | --- | --- |
| `activity_logs` | Audit trail for platform, property, staff, and catalogue writes | Nullable `property_id`, `jsonb` audit diff only |
| `platform_settings` | Single-row typed platform switches | CHECK `id = 1`, typed columns |
| `features` | Per-property feature flags (`go.laravel.com/feature`) | Scope `property:{id}` |
| `property_code_counters` | Atomic sequential property codes (`RM1101+`) | Race-free counter |
| `property_settings` | 1:1 operating settings per property | Typed columns, single currency on property |
| `property_groups` | Multi-property operator grouping | Case-insensitive unique name |
| `roles`, `role_permissions` | Per-property RBAC | Property-scoped, typed permission enum |
| `property_memberships` | Active/deactivated staff access + role per property | Unique `(property_id, user_id)` |
| `staff_invitations` | Hashed 7-day email invitations | Partial unique open invite, lowercase email |
| `transaction_codes`, `transaction_code_versions` | Accounting classification + rename history | Never deleted, unique `(property_id, code)` |
| `charge_items` | Extra fees & add-on catalogue | Owns unique transaction code, CHECK constraints |
| `tax_transaction_codes` | Which charge codes each tax applies to | Composite PK |
| `payment_methods` | Cash, card, bank transfer, e-wallet, OTA collected | Owns unique transaction code, surcharge rules |
| `unit_revenue_policies` | No-show, cancellation, early departure, late checkout policies | Unique `(property_id, policy_type)` |

## Pages and routes

| Method & URL | Route name | Handler | Inertia page |
| --- | --- | --- | --- |
| `GET/POST /forgot-password` | `password.request`, `password.email` | `passwords` | `Auth/ForgotPassword` |
| `GET/POST /reset-password/{token}` | `password.reset`, `password.update` | `passwords` | `Auth/ResetPassword` |
| `GET/PUT /account/password` | `account.password.edit`, `.update` | `accountpasswords` | `Account/Password` |
| `GET /admin/properties` | `admin.properties.index` | `adminproperties.Index` | `Admin/Properties` |
| `POST /admin/properties` | `admin.properties.store` | `adminproperties.Store` | redirect |
| `POST /admin/properties/{code}/suspensions` | `admin.properties.suspensions.store` | `adminpropertysuspensions.Store` | redirect |
| `DELETE /admin/properties/{code}/suspensions` | `admin.properties.suspensions.destroy` | `adminpropertysuspensions.Destroy` | redirect |
| `PUT /admin/properties/{code}/features/{feature}` | `admin.properties.features.update` | `adminfeatures.Update` | redirect |
| `GET/PUT /admin/settings` | `admin.settings.edit`, `.update` | `adminsettings` | `Admin/Settings` |
| `POST /admin/property-groups` | `admin.property-groups.store` | `adminpropertygroups.Store` | redirect |
| `GET/PUT /p/{code}/settings/property` | `settings.property.edit`, `.update` | `propertysettings` | `Settings/Property` |
| `GET /p/{code}/settings/staff` | `settings.staff.index` | `staff.Index` | `Settings/Staff` |
| `POST /p/{code}/settings/staff/invitations` | `settings.staff.invitations.store` | `staffinvitations.Store` | redirect |
| `DELETE /p/{code}/settings/staff/invitations/{invitation}` | `settings.staff.invitations.destroy` | `staffinvitations.Destroy` | redirect |
| `POST /p/{code}/settings/staff/{user}/deactivations` | `settings.staff.deactivations.store` | `staffdeactivations.Store` | redirect |
| `DELETE /p/{code}/settings/staff/{user}/deactivations` | `settings.staff.deactivations.destroy` | `staffdeactivations.Destroy` | redirect |
| `PUT /p/{code}/settings/staff/{user}/role` | `settings.staff.role.update` | `staffroles.Update` | redirect |
| `POST /p/{code}/settings/staff/access` | `settings.staff.access.store` | `staffaccess.Store` | redirect |
| `GET/POST /invitations/{token}` | `invitations.show`, `invitations.accept` | `invitations` | `Auth/AcceptInvitation` |
| `POST/PUT /p/{code}/settings/roles` | `settings.roles.store`, `.update` | `roles` | redirect |
| `GET /p/{code}/settings/catalogues` | `settings.catalogues.index` | `catalogues.Index` | `Settings/Catalogues` |
| `POST/PUT /p/{code}/settings/charge-items` | `settings.charge-items.store`, `.update` | `chargeitems` | redirect |
| `POST/PUT /p/{code}/settings/taxes` | `settings.taxes.store`, `.update` | `taxes` | redirect |
| `POST/PUT /p/{code}/settings/payment-methods` | `settings.payment-methods.store`, `.update` | `paymentmethods` | redirect |

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/platform_admin_test.go` | `PlatformAdminTest`, `PlatformSettingsTest` | Admin-only 404 isolation, settings update + activity log, property suspend/reactivate |
| `tests/feature/feature_flags_test.go` | `FeatureFlagsTest` | Per-property feature flag toggle, isolation between properties, activity log |
| `tests/feature/property_settings_test.go` | `PropertySettingsTest`, `SeedPropertyDefaultsTest` | Atomic `RM1101+` codes, idempotent `SeedPropertyDefaults`, profile & general settings |
| `tests/feature/staff_and_roles_test.go` | `StaffInvitationTest`, `RolePermissionTest`, `PropertyGroupAccessTest` | Invite/accept/revoke, owner lock, last-owner protection, cross-property group access & isolation |
| `tests/feature/catalogues_test.go` | `TransactionCodeTest`, `ChargeItemTest`, `PaymentMethodTest`, `TaxTest` | System codes, code rename version history, charge item & payment method lifecycles, surcharge validation |
| `tests/feature/passwords_test.go` | Estatell auth/password tests | Forgot password queues reset email, reset token updates password, change own password |

## Open questions

- Two-factor authentication (TOTP) requires adding an OTP Go package (approval needed per `AGENTS.md`). Deferred until approved.
