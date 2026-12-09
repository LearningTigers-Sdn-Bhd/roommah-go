# MyKad desk reader (server side)

**Scope:** Port (`MyKad reader` — server side per Decision 106)
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/11-guests/05-mykad-reader.md`, `docs/11-guests/02-identity-documents.md`
- Code (read for behaviour only):
  - `app/Actions/Guests/SetGuestDetails.php`
  - `app/Actions/Guests/AddIdentityDocument.php`
  - `app/Http/Controllers/Guests/MykadReaderDownloadController.php`
  - `app/Services/Guests/MykadReaderRelease.php`
  - `resources/js/hooks/use-mykad-reader.ts` (for the bridge payload shape)
- Tests (the expected results):
  - `tests/Feature/Guests/MykadReaderDownloadTest.php`
  - `tests/Feature/Guests/GuestIdentityDocumentTest.php`

## What changes for short-term rentals

- Roommah builds the server-side ingest endpoints and public installer redirect now; the front-desk reader bridge app and browser polling UI are ported later (Decision 106).
- Desk submissions go through Roommah's existing guest profile and encrypted identity-document actions (`actions/ledger`), preserving Roommah's HMAC blind index, private scan storage, and PII-free activity logs.

## Behaviour

1. **Apply a MyKad scan to a chosen guest (`POST /p/{code}/guests/{guest}/mykad-scans`)**:
   - Requires `guests.manage` and `guests.view-documents`, scoped to the property (`404` across properties or for merged guests).
   - Refuses anonymized or merged guests without modifying them.
   - Normalizes the 12-digit MyKad IC number (strips dashes/spaces, rejects non-12-digit values), defaults `nationality_code` and `country_code` to `MY`, joins optional `address_line2` into `address_line1`, and records optional `state`/`postal_code` on `billing_state`/`billing_postcode`.
   - Updates the guest's profile fields (replacing card fields by default, or filling only blanks when `keep_existing` is `true`). Never clears existing `email`, `phone`, VIP flag, blacklist, or notes.
   - Stores or deduplicates the `mykad` `GuestIdentityDocument` (matching by `number_blind_index` on the same guest so re-scanning the same card does not create duplicate rows), encrypting the IC number and setting `issuing_country_code = "MY"`.
   - If `photo_base64` (raw base64 or `data:image/...;base64,...`) or multipart `front_scan` is supplied, validates decoded size (`<= 10 MiB`) and sniffs the actual image bytes (`image/jpeg`, `image/png`, `image/webp`) via `http.DetectContentType`, storing the portrait in private storage (`private/id-docs/{propertyID}/{guestID}/front-{rand}.bin`) as `front_scan`.
   - Returns masked document data (`masked_number: "•••• 1234"`, `has_front_scan`) and guest summary — never echoes plaintext IC numbers or portrait base64.
2. **Submit a desk MyKad scan without a pre-selected guest (`POST /p/{code}/guests/mykad-scans`)**:
   - Requires `guests.manage` and `guests.view-documents`.
   - Searches active (non-anonymized, non-merged) guests at the property by the IC's HMAC blind index:
     - **0 matches**: atomically creates a new guest and adds the MyKad document (+ optional portrait), returning `201` (`matched: false`).
     - **1 match**: fills blank fields on that guest (`keep_existing: true`) and attaches the portrait if missing, returning `200` (`matched: true`).
     - **2+ matches**: refuses with `409 multiple_guests_matched` and the candidate `{id, name}` list so staff choose or merge profiles explicitly.
3. **Public MyKad Reader installer redirect (`GET /downloads/mykad-reader/{platform}`)**:
   - Redirects `windows` and `mac` to the configured release version (`MYKAD_READER_VERSION`, default `2.0.0`) under `MYKAD_READER_RELEASE_BASE_URL`.
   - Returns `404` for unsupported platforms (e.g. `linux`).

## Rules

- **IC validation**: normalized MyKad number must be exactly 12 ASCII digits.
- **PII and storage rules**:
  - IC number is stored encrypted (`crypt.EncryptString`) with an HMAC blind index (`ComputeIdentityBlindIndex`) and `number_last4` only.
  - Portrait images are stored on private storage, never in public storage or DB columns.
  - `activity_logs` records only changed field names and `document_id`, never IC numbers, guest names, addresses, or portraits.
  - `bootstrap/app.go` `DontFlash` includes `ic_number`, `number`, and `photo_base64` so validation failures never flash sensitive inputs into session storage.
- **Permissions**: staff lacking `guests.manage` OR `guests.view-documents` receive `403`. Cross-property guests return `404`.

## Data

- Reuses existing `guests` and `guest_identity_documents` tables; no new tables required.

## Pages and routes

- `POST /p/{code}/guests/mykad-scans`
- `POST /p/{code}/guests/{guest}/mykad-scans`
- `GET /downloads/mykad-reader/{platform}`

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `tests/feature/ledger/mykad_reader_test.go` | `MykadReaderDownloadTest.php`, `GuestIdentityDocumentTest.php` | Create/match/conflict by blind index, fill chosen guest keeping email/phone, `keep_existing`, portrait base64 sniff & private storage, duplicate scan idempotency, anonymized/merged refusal, PII-free activity logs, permissions 403, cross-property 404, Windows/macOS download redirects & unsupported OS 404 |

## Open questions

None.
