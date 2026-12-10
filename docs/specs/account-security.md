# Account Security: TOTP Two-Factor & New-Device Email OTP

**Scope:** Core (TOTP two-factor) & Port (new-device check) — from [features.md](../features.md)
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs:
  - `docs/01-platform/01-platform-admins.md` (two-factor for admins, `SUPPORT_REQUIRE_2FA`)
  - `docs/01-platform/09-new-device-check.md` (new-device email OTP & trusted browsers)
- Code (read for behaviour only):
  - `config/fortify.php` (`twoFactorAuthentication` with `confirm: true`, `confirmPassword: true`, 6 digits, 30s step, ±1 skew, 8 recovery codes)
  - `config/estatell.php` (`support_require_two_factor` from `SUPPORT_REQUIRE_2FA`)
  - `app/Providers/FortifyServiceProvider.php` (`two-factor` 5/min limiter, `login-otp` 10/min limiter)
  - `app/Http/Middleware/RequireSupportTwoFactor.php`
  - `app/Actions/Fortify/RedirectIfTwoFactorOrNewDevice.php`
  - `app/Services/Account/NewDeviceCodes.php` (`VALID_MINUTES = 15`, `RESEND_SECONDS = 60`, `MAX_ATTEMPTS = 5`)
  - `app/Services/Account/TrustedDevices.php` (`COOKIE = 'estatell_device'`, `TRUST_DAYS = 90`)
  - `app/Services/Account/DeviceDescriber.php`
  - `app/Actions/Account/SendNewDeviceCode.php`, `ConfirmNewDeviceSignIn.php`, `TrustDevice.php`
  - `app/Http/Controllers/Auth/DeviceVerificationController.php`
  - `app/Http/Controllers/Account/SecurityController.php`
  - `app/Notifications/NewDeviceCodeNotification.php`
  - `database/migrations/2025_08_14_170933_add_two_factor_columns_to_users_table.php`
  - `database/migrations/2026_11_19_014457_create_user_trusted_devices_table.php`
  - `database/migrations/2026_11_19_014458_create_email_otps_table.php`
- Tests (the expected results):
  - `tests/Feature/Auth/TwoFactorChallengeTest.php`
  - `tests/Feature/Auth/SupportTwoFactorTest.php`
  - `tests/Feature/Account/SecurityTest.php`
  - `tests/Feature/Account/DeviceVerificationTest.php`

## What changes for short-term rentals

- Uses `github.com/pquerna/otp` instead of Laravel Fortify / `pragmarx/google2fa`.
- Adds explicit replay protection (`users.two_factor_last_used_step`) so a valid TOTP code cannot be reused within the same or an earlier 30-second step.
- Recovery codes are stored as bcrypt hashes (one-time use, 8 codes, shown once on confirmation or regeneration).
- Trusted-device cookie is named `roommah_device` (replacing `estatell_device`), encrypted and signed by `middleware.EncryptCookies`, with `HttpOnly`, `Secure`, `SameSite=Lax`, and 90-day lifetime.

## Behaviour

Sign-in and owner registration share a desktop photo panel and a single-column form on phones. All authentication pages use the fixed Roommah brand palette shared with the homepage. Sign-in and registration use full-width primary actions and field-level errors. Sign-in provides a password visibility toggle and a password recovery link.

1. **TOTP two-factor setup & management (`/account/security`):**
   - Optional per user by default.
   - **Enable:** User enters current password (`POST /account/two-factor`). Server generates a TOTP secret (issuer `Roommah`, 6 digits, 30s period, SHA-1), encrypts it with `go.laravel.com/crypt`, stores it on `users.two_factor_secret` with `two_factor_confirmed_at = NULL`, and displays the QR code PNG data URL and base32 setup key. 2FA is **not active** until confirmed.
   - **Confirm:** User submits a 6-digit TOTP code (`POST /account/two-factor/confirm`). Server validates with ±1 step skew, records `two_factor_last_used_step`, sets `two_factor_confirmed_at`, generates 8 one-time recovery codes (stored bcrypt-hashed), and flashes the plaintext codes once.
   - **Regenerate recovery codes:** Requires confirmed 2FA and current password (`POST /account/two-factor/recovery-codes`). Replaces all stored hashes with 8 new codes and flashes them once.
   - **Disable:** Requires current password (`DELETE /account/two-factor`). Clears secret, recovery codes, confirmed timestamp, and last used step.
2. **TOTP login challenge (`/two-factor-challenge`):**
   - When a user with confirmed TOTP enters a valid email + password at `/login`, they are not signed in yet. Session stores `login.2fa.id` and `login.2fa.remember`, and redirects to `/two-factor-challenge`.
   - User submits either a 6-digit `code` or a `recovery_code`.
   - Challenge is rate-limited to 5 attempts per minute per pending user.
   - Replayed TOTP codes (step <= `two_factor_last_used_step`) are rejected.
   - A recovery code works once (removed from stored hashes inside a row-locked transaction).
   - Deactivated users cannot complete the challenge.
3. **Require 2FA for platform admins (`SUPPORT_REQUIRE_2FA`):**
   - Default `false` (`services.Services.SupportRequireTwoFactor`).
   - When `true`, platform admins without confirmed TOTP are blocked from admin write actions (`POST`/`PUT`/`PATCH`/`DELETE` under `/admin/...`) with `403` on JSON requests or redirect back with an error toast on web requests. Viewing `/admin/...` and signing in stay open.
   - Shared Inertia prop `supportTwoFactor` is `{ required: bool }` for admins without confirmed 2FA, and `null` otherwise.
4. **New-device email OTP (`/login/verify-device`):**
   - Applies only when `!user.IsAdmin && user.EmailDeviceCheck && !user.HasConfirmedTwoFactor()` and environment is not `demo`.
   - If the browser carries a valid, unexpired `roommah_device` cookie matching a row in `user_trusted_devices` for that user, sign-in completes immediately and moves `last_used_at` / `expires_at` forward by 90 days.
   - Otherwise, a 6-digit `crypto/rand` code is bcrypt-hashed into `email_otps` (15-minute expiry, 0 attempts), emailed immediately (never queued, never logged) with browser/OS label and IP address, session stores `login.device.id` and `login.device.remember`, and user is redirected to `/login/verify-device`.
   - Submitting the right code verifies atomically (`attempts < 5` and `expires_at > now`), deletes the OTP row, signs the user in, creates/updates `user_trusted_devices` (keeping any existing browser token so shared front-desk PCs stay trusted for all staff), and sets the `roommah_device` cookie.
   - Wrong codes increment `attempts`; after 5 wrong tries the code is exhausted even if the right code is later submitted.
   - Resend (`POST /login/verify-device/resend`) is allowed once per 60 seconds and replaces the previous code.

## Rules

- TOTP: 6 digits, 30-second period, SHA-1, ±1 step skew (`step-1`, `step`, `step+1`), atomic monotonic `two_factor_last_used_step` replay guard.
- TOTP challenge rate limit: 5 attempts per minute per pending user (`rate.PerMinute(5)`).
- Recovery codes: 8 codes (`XXXXX-XXXXX`), bcrypt-hashed in JSON array, single-use, regenerable with password.
- Email OTP: 6 digits from `crypto/rand`, bcrypt-hashed, 15-minute validity (`NewDeviceCodeValidMinutes = 15`), max 5 attempts per code (`NewDeviceCodeMaxAttempts = 5`), 10 requests/min route throttle, 60-second resend cooldown (`NewDeviceCodeResendSeconds = 60`).
- Trusted browser cookie: `roommah_device`, 40-char random alphanumeric token, encrypted & signed by `middleware.EncryptCookies`, `HttpOnly`, `Secure`, `SameSite=Lax`, 90-day sliding lifetime (`TrustedDeviceDays = 90`), SHA-256 hash stored per `(user_id, token_hash)`.
- Never log plaintext OTP codes, TOTP secrets, or recovery codes.
- The log mailer records the message type, recipient domains, message ID and timestamp. Production requires a delivery mailer at startup. Local development can send to a Mailpit SMTP catcher. Tests read messages through the fake mailer.

## Data

| Table | Columns / Rules |
| --- | --- |
| `users` (altered) | `two_factor_secret TEXT`, `two_factor_recovery_codes TEXT`, `two_factor_confirmed_at TIMESTAMPTZ`, `two_factor_last_used_step BIGINT`, `email_device_check BOOLEAN NOT NULL DEFAULT true` |
| `email_otps` | `id`, `user_id` (unique FK cascade), `code_hash`, `attempts` (default 0), `expires_at`, `created_at` |
| `user_trusted_devices` | `id`, `user_id` (FK cascade), `token_hash CHAR(64)`, `device_name VARCHAR(100)`, `last_used_at`, `expires_at` (indexed), timestamps, `UNIQUE (user_id, token_hash)` |

## Pages and routes

| Method & URL | Route name | Handler | Inertia page |
| --- | --- | --- | --- |
| `GET /two-factor-challenge` | `two-factor.login` | `twofactorchallenges.Create` | `Auth/TwoFactorChallenge` |
| `POST /two-factor-challenge` | `two-factor.login.store` | `twofactorchallenges.Store` | redirect |
| `GET /login/verify-device` | `login.otp.show` | `deviceverifications.Create` | `Auth/VerifyDevice` |
| `POST /login/verify-device` | `login.otp.store` | `deviceverifications.Store` | redirect |
| `POST /login/verify-device/resend` | `login.otp.resend` | `deviceverificationresends.Store` | redirect |
| `GET /account/security` | `account.security.edit` | `accountsecurity.Edit` | `Account/Security` |
| `POST /account/two-factor` | `account.two-factor.store` | `twofactorsetup.Store` | redirect |
| `DELETE /account/two-factor` | `account.two-factor.destroy` | `twofactorsetup.Destroy` | redirect |
| `POST /account/two-factor/confirm` | `account.two-factor.confirm` | `twofactorconfirmations.Store` | redirect |
| `POST /account/two-factor/recovery-codes` | `account.two-factor.recovery-codes.store` | `recoverycodes.Store` | redirect |

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/two_factor_test.go` | `TwoFactorChallengeTest`, `SecurityTest`, `SupportTwoFactorTest` | Enable requires password & stays inactive until confirmed, confirm generates 8 recovery codes, login challenge with TOTP & ±1 skew, wrong code, replayed code rejected, recovery code works once, regenerate recovery codes, 5/min challenge rate limit, disable requires password, `SUPPORT_REQUIRE_2FA` blocks admin writes without confirmed 2FA |
| `tests/feature/device_verification_test.go` | `DeviceVerificationTest` | New device gets 6-digit email OTP with device/IP and stays guest, right code signs in & sets 90-day HttpOnly Secure cookie, trusted browser skips code & slides trust forward, shared browser works for multiple users, expired/other user trust asks for code, TOTP users and admins skip email OTP, 15-min expiry, 5 wrong-code limit exhausts code, code works once, 60-sec resend limit replaces old code, deactivated user rejected |

## Open questions

None.
