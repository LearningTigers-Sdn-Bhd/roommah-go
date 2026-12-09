# Kiosk server

**Scope:** Port

**Status:** Done

## Source in Estatell

- Docs under `docs/28-api-access/` in Estatell, files 02, 03 and 05. The client contract is `estatell-kiosk/docs/KIOSK_API.md`.
- Behaviour in `app/Actions/Kiosk/`, `app/Services/Kiosk/` and the kiosk pairing actions in `app/Actions/ApiAccess/`.
- Expected cases in `tests/Feature/Kiosk/` and kiosk cases in `tests/Feature/ApiAccess/`.

## What changes for short-term rentals

The server exposes JSON endpoints for staff and kiosks. The kiosk client and hardware drivers are deferred. Decisions 106 and 112–115 govern early arrival, room and key access, PIN-only operation, registration-card checks and payment eligibility. The staff endpoints can be used without a new settings page. The API uses the property's existing language-independent registration terms and English messages. The establishment's current Roommah pre-check-in links can be scanned as QR values, with the same signature and expiry. Roommah keeps its own API token and idempotency semantics.

## Behaviour

1. A platform administrator enables the off-by-default Kiosks flag per property. Verified staff with `settings.manage` can list devices, create a ten-minute pairing code, update walk-in and idle timeout settings and revoke devices. Support sessions have no access. The code is returned once with a no-store response. Revoking a device also revokes its bearer token. Disabling the flag suspends this API and staff endpoints until the flag is restored.
2. The kiosk exchanges a one-use code for a `kiosk:*` bearer token. Pairing serializes code use and never persists the plaintext. The paired device identity is required on all subsequent endpoints. Config reports PIN mode, available language, currency, walk-in enablement and idle timeout.
3. Find accepts a trimmed, case-insensitive reference or a signed pre-check-in URL, scoped to the property. A reference matching multiple stays is refused and asks for a per-stay QR. The same failure allowance covers by-ID reads and writes. A valid lookup does not erase earlier misses.
4. Confirmed, unended stays can update identity and guest details and sign the published registration terms before check-in opens. The response reports the outstanding steps and the opening time. Identity uses the guest document encryption and preserves filled details. Guest corrections can replace name and nationality. Signing freezes the existing registration-card snapshot.
5. Check-in opens at the property's check-in time on the arrival date and uses the open business date and stay window. Earlier eligibility reads report `check_in_time_not_reached`, and an early check-in gets a `409` naming the opening time. The server checks required payment and runs the existing stay transition. When an enabled foreign-only tax applies and the guest has no nationality, check-in returns `409 nationality_required` and asks the guest to add it on the guest details screen. A checked-in stay keeps its room and PIN private to the device that performed the current check-in for 30 minutes. PIN polling uses queued door-lock data and never sends a remote request. Card routes return `card_unknown` with PIN instructions.
6. A checked-in stay can be found for check-out on its departure day. Folio shows the decimal-derived balance in minor units. Check-out runs the existing ledger transition and queues existing passcode cleanup. It reports `invoice_sent: false` and `pin_removal_queued`.
7. Enabled walk-in quotes reuse Roommah rates, inventory, occupancy and age-band pricing. The server computes prices and books an unpaid ten-minute hold with the selected type. Expiry releases unpaid inventory. A recorded completed payment or check-in keeps the stay. A retry does not renew a hold.

## Rules

- Every stay, room, guest, device and ledger read is scoped by the authenticated property. Checked-in stays from staff or other devices can be found for check-out without exposing their room.
- Each mutating authenticated kiosk call uses Roommah's API idempotency middleware. Replays of check-in must still pass the current room access check. PINs are never put in replay bodies or activity records.
- The shared lookup allowance stops a device after ten misses in five minutes. Pairing and walk-in have individual limits. All kiosk replies are private and use `Cache-Control: no-store`.
- Walk-in accepts one age from 0 to 17 per child, one to 30 nights, up to 20 adults and 20 children. For MYR 155.00 the API returns `amount_minor: 15500` and `currency: MYR`; all arithmetic uses ledger decimals.

## Data

Property-scoped kiosk devices retain pairing metadata and a reference to the existing token. Per-property settings hold the walk-in switch and idle timeout, 60 seconds by default and 15–600 seconds when configured. Check-in attribution refers to the device and current check-in timestamp. A nullable walk-in expiry on the stay tracks the unpaid inventory hold. Guest details, folio balances, registration cards and PINs stay in their existing records.

## Pages and routes

| Base | Routes |
| --- | --- |
| `/p/{code}/settings/kiosks` | `GET /`, `POST /`, `PUT /settings`, `POST /{kiosk}/revoke` |
| `/api/kiosk/v1` | `POST /pair`, `GET /me`, `GET /config`, `POST /bookings/find`, `POST /walk-in/quote`, `POST /walk-in/book`, `POST /cards/lookup` |
| `/api/kiosk/v1/stays/{stay}` | `POST /identity`, `POST /guest`, `GET /registration-card`, `POST /registration-card/sign`, `GET /eligibility`, `POST /check-in`, `GET /key`, `POST /cards`, `GET /folio`, `POST /check-out` |

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestKioskFeatureFlagPermissionsCrossPropertyAndSupportBlock`, `TestKioskPairingOneTimeUseAndConfig`, `TestKioskSettingsFlagToggleAndRevoke`, `TestKioskPairingCodeExpiresAfterTenMinutes` | `tests/Feature/ApiAccess` kiosk pairing tests | Code expiry, one-time exchange, property and permission boundaries, feature flag, support session block and revocation |
| `TestKioskFindByReferenceQRAndAmbiguousGroup`, `TestKioskEarlyArrivalAllowsPreCheckInStepsButNotCheckIn`, `TestKioskSharedLookupLockoutDoesNotResetOnSuccess` | `KioskBookingFindTest.php`, `KioskQrTest.php`, `KioskStayIdentityTest.php`, `KioskRegistrationCardTest.php` | Reference, signed pre-check-in QR, ambiguous group refusal, early arrival pre-check-in steps, encrypted document upsert, guest correction, terms signing and shared 10-miss lockout |
| `TestKioskCheckInGatesDomesticVsForeignAndTimeCheck`, `TestKioskDeviceBoundKeyWindowAndReplayBlock`, `TestKioskCardRequestsRefusedAndCheckOutQueuesPinRemoval` | `KioskCheckInTest.php`, `KioskKeyTest.php`, `KioskCheckOutTest.php` | Payment, time, card and nationality gates (nationality prompt, then success after correction), domestic vs foreign tourism tax, 30-minute same-device room/key/replay access, queued PIN polling without sync TTLock calls, PIN-only card refusal and check-out settlement/cleanup |
| `TestKioskWalkInDisabledAndValidation`, `TestKioskWalkInQuoteBookIdempotencyAndHoldExpiry`, `TestKioskWalkInPaidHoldIsProtectedFromExpiry` | `KioskWalkInTest.php` | Server price (`MYR 155.00` -> `15500`), availability, child ages, 10-minute hold expiry, paid-hold protection and idempotent replay without renewal |

## Open questions

None. Foreign-only collected taxes now follow guest nationality for every stay without a booking hold (Decision 111).
