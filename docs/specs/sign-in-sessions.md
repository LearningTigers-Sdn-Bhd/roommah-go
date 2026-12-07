# Sign-in sessions

**Scope:** Port from [features.md](../features.md).
**Status:** Done. The sign-in log, new-device check and trusted devices were built earlier. This adds session tracking, the user's own list and "Sign out other devices". A list of trusted devices with "Forget this device" is open, as it is in Estatell.

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/01-platform/07-sign-in-log.md`, `docs/01-platform/09-new-device-check.md`
- Code `app/Actions/Account/TouchSignInSession.php`, `RecordSignOut.php`, `LogOutOtherDevices.php`

## Behaviour

- A successful web sign-in stores its `sign_in_events` row id in the session and sets `last_active_at`.
- Every signed-in request moves `last_active_at` forward, at most once a minute per session (`guards.TouchSignInSession`).
- Signing out sets `signed_out_at` on that row.
- The account security page lists the user's open sign-ins active in the last 30 days: browser, system, when it signed in, when it was last active, and which one is this device.
- **Sign out other devices:** the user confirms their password. `auth.UpdatePassword` stores a new hash, so every other session and "remember me" cookie fails its fingerprint check on the next request. This device keeps the new fingerprint. The other open rows get `signed_out_at`.

## Rules

- A wrong password changes nothing.
- Rows from before this change have no `last_active_at` and do not show in the list.
- Support sign-ins (view as) do not write sign-in rows, as before.

## Tests

`tests/feature/access/sign_in_sessions_test.go`
