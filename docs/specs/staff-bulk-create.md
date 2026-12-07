# Staff bulk creation

**Scope:** Core from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/03-staff/01-staff-and-invitations.md` and `docs/03-staff/03-temp-passwords.md`
- Code `app/Actions/Staff/`, including `CreateStaffWithTemporaryPassword` and `ExportTemporaryPasswords`
- Tests `tests/Feature/Staff/BulkAddStaffTest.php` and `tests/Feature/Staff/TemporaryPasswordTest.php`

## What changes for short-term rentals

Use Roommah's Operations and Cleaning roles where the reference uses Front desk and Housekeeping. Credentials are returned only in the successful creation response, following Roommah's existing temporary-password pattern. Staff pick the handoff format before submitting. Passwords never appear in page props, logs or persistent storage as recoverable text.

## Behaviour

Staff with `staff.manage` open Bulk add from team settings, enter staff rows or upload a CSV or XLSX file, and review the rows before creating accounts. Imports append rows to the grid and do not create accounts. Staff can download empty templates. After submission the accounts are created together and the browser makes the selected credential handoff available.

## Rules

- Up to 200 rows and 1 MB per file. File headers are `name`, `email`, and `role` and are matched without case or surrounding spaces. Skip blank rows. Imported role labels match active grantable roles ignoring case.
- Trim names and lowercase emails. Reject duplicate emails within the request, accounts and outstanding invitations, and roles the actor cannot grant. Validation identifies the affected row. A failed row saves no accounts or memberships.
- Generate a random password, store its hash, mark the email verified, and expire the password after 14 days. The existing sign-in flow requires a password change before staff can enter the app.
- Return CSV, XLSX, PDF or copyable text once, with `Cache-Control: private, no-store`. Record the issuance and format without including passwords. Support sessions cannot create staff.

## Data

Use existing `users`, `property_memberships`, roles and `activity_logs`. Each membership and role lookup uses the current property. Global identity checks prevent reclaiming someone else's account. No new credential tables.

## Pages and routes

`GET` and `POST /p/{code}/settings/staff/bulk` open and submit the grid. `POST /p/{code}/settings/staff/import` parses a file. `GET /p/{code}/settings/staff/import-template/{format}` serves CSV or XLSX templates.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestBulkStaffCreateIssuesTemporaryPasswordsOnce` | `BulkAddStaffTest.php` and `TemporaryPasswordTest.php` | Two verified staff members, case normalization, 14-day credentials and forced password change |
| `TestBulkStaffCreateRejectsWholeBatch` | `BulkAddStaffTest.php` | Duplicate emails, existing accounts, invalid roles and atomicity |
| `TestBulkStaffImportPreviewsRows` | `BulkAddStaffTest.php` | CSV/XLSX preview, row errors, template and scoped permissions |

## Open questions

None.
