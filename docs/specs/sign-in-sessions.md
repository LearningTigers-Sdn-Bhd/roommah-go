# Sign-in sessions

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/01-platform/07-sign-in-log.md`, `docs/01-platform/09-new-device-check.md`
- Code `app/Actions/Account/TouchSignInSession.php`, `RecordSignOut.php`, `LogOutOtherDevices.php`, `TrustDevice.php`

## Behaviour

- A successful web sign-in stores its `sign_in_events` row id in the session and sets `last_active_at`.
- Every signed-in request moves `last_active_at` forward, at most once a minute per session (`guards.TouchSignInSession`).
- Signing out sets `signed_out_at` on that row.
- The account security page lists the user's open sign-ins active in the last 30 days: browser, system, when it signed in, when it was last active, and which one is this device.
- **Sign out other devices:** the user confirms their password. `auth.UpdatePassword` stores a new hash, so every other session and "remember me" cookie fails its fingerprint check on the next request. This device keeps the new fingerprint. The other open rows get `signed_out_at`.
- **Trusted devices:** the account security page lists active (unexpired) trusted devices for the user (`deviceName`, `lastUsedAt`, `expiresAt`, and `current` when matching the browser's `roommah_device` cookie). Users can forget any trusted device via `DELETE /account/trusted-devices/{device}`. Forgetting the current device also clears the `roommah_device` cookie.

## Rules

- A wrong password changes nothing.
- Rows from before this change have no `last_active_at` and do not show in the list.
- Support sign-ins (view as) do not write sign-in rows, as before.
- Trusted device queries filter strictly by `user_id` and `expires_at > now()`; `token_hash` is never returned to the browser. Attempting to forget another user's device returns `404`.

## Tests

`tests/feature/access/sign_in_sessions_test.go` (`TestSignInSessionsListLogOutOthersAndSignOut`, `TestTrustedDevicesListForgetOwnAndBlockOtherUsers`)
