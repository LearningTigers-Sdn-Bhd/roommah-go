# Terms resolution and locales

**Scope:** Port (from [features.md](../features.md))
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs: `docs/16-registration/03-terms-resolution-and-locales.md`
- Code (read for behaviour only): `app/Services/Registration/RegistrationTermsResolver.php`, `app/Services/Kiosk/KioskRegistrationTerms.php`, `app/Actions/Registration/CreateTermsDocument.php`, `app/Actions/Registration/PublishRegistrationTerms.php`, `app/Actions/Registration/DeleteTermsDocument.php`
- Tests (the expected results): `tests/Feature/Registration/RegistrationTermsResolverTest.php`, `tests/Feature/Kiosk/KioskRegistrationCardTest.php`

## What changes for short-term rentals

- Uses Roommah's `unit_types` table (`unit_types.terms_document_id`) in place of Estatell's `room_types`.
- Keeps Roommah's existing relational checklist items (`registration_card_term_items`) and renders placeholders (`{{property_name}}`, `{{check_in_time}}`, `{{check_out_time}}`) across staff, guest, kiosk and PDF flows.

## Behaviour

1. Every property has a default `Standard` registration terms document seeded with version 1 in both English (`en`) and Bahasa Malaysia (`ms`).
2. Staff with `settings.manage` can create additional named registration terms documents (for example `Dorm` or `Villa`), delete unused non-default documents, publish new immutable versions per `(document, locale)`, and link a unit type to a specific terms document.
3. `ledger.ResolveRegistrationTerms` resolves terms for `(property, unitType, guest, requestedLocale)`:
   - **Document:** the unit type's `terms_document_id` (scoped to `property_id` and `kind = 'registration_terms'`), falling back to the property default document. A document with no published versions is skipped. Another property's document or a `confirmation_letter` is never used.
   - **Locales offered:** locales (`en`, `ms`) that have at least one published version in the chosen document.
   - **Starting locale:** `requestedLocale`, else `guest.preferred_locale`, else `property_settings.default_locale` (each only if offered by the document), else the first available locale.
   - **Version:** latest published version (`order by version desc`) for that `(document, locale)`.
   - Returns `nil` when no published registration terms exist.
4. **Guest signing flow:** switching locale navigates via a signed URL with `preserveState` so guest input is kept while checklist ticks reset because the wording changed. Signing freezes the exact resolved version (`terms_id`, document name, locale, version, rendered text, checklist items) into `registration_cards.snapshot` and updates `guests.preferred_locale`.
5. **Staff flow and PDF:** draft cards resolve live terms (and pick up newly published versions until signed). Signed cards and signed PDFs (`?format=pdf`) render strictly from the frozen snapshot with localized labels. If a stay's unit type changes after signing to a different terms document, the card stays valid and staff see a notice offering optional void and re-sign.
6. **Kiosk API:** `GET /api/kiosk/v1/stays/{stay}/registration-card` and `POST .../sign` parse `Accept-Language` and resolve terms through the same resolver, matching `terms_version` against the resolved version and freezing the snapshot on sign.

## Rules

- Issued (signed) registration cards and their PDFs never change when newer terms versions are published or unit types change.
- Cross-property terms document references are refused on save and ignored by the resolver.
- Default documents and documents linked to unit types or signed cards cannot be deleted.

## Data

Migration `2026_12_09_160000_add_terms_documents_and_locales`:

- `terms_documents`: `property_id`, `kind` (`registration_terms` | `confirmation_letter`), `name`, `is_default` (partial unique index per `(property_id, kind)`).
- `registration_card_terms`: adds `terms_document_id`, `published_at`, `published_by`, and unique `(terms_document_id, locale, version)`.
- `unit_types`: adds nullable `terms_document_id`.
- `guests`: adds nullable `preferred_locale` (`en` | `ms`).
- `registration_cards.snapshot` (jsonb, frozen on signed cards per `AGENTS.md`): adds `termsDocumentName`, `termsLocale`, `termsVersion`.

## Pages and routes

- `GET/PUT /p/{code}/settings/registration-card` (`Settings/RegistrationCard.tsx`)
- `POST /p/{code}/settings/registration-card/documents`, `DELETE /p/{code}/settings/registration-card/documents/{document}`
- `GET /p/{code}/stays/{stay}/registration-card` (`Stays/RegistrationCard.tsx`, `?format=pdf`)
- `GET /guest/{code}/stays/{stay}/registration-card` & `POST .../sign` (`Guest/RegistrationCard.tsx`)
- `GET /api/kiosk/v1/stays/{stay}/registration-card` & `POST .../sign`

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestRegistrationTermsResolverPriorityAndFallbacks` | `RegistrationTermsResolverTest` (cases 1–6) | Default doc/locale, guest preference, explicit override, latest version, unit type doc override, missing locale fallback, empty doc fallback |
| `TestRegistrationTermsResolverTenantIsolationAndNoPublishedTerms` | `RegistrationTermsResolverTest` (cases 7–9) | Cross-property document rejected/ignored, confirmation letter ignored, nil when no published terms |
| `TestGuestAndStaffRegistrationCardLocaleSwitchingFrozenSnapshotAndPDF` | `RegistrationCardSigningTest` & `RegistrationCardTest` | Guest locale switching, preferred_locale update, frozen snapshot & PDF unchanged after v3 publish, staff document creation & Malay publish |
| `TestKioskRegistrationCardResolvesByAcceptLanguageAndUnitType` | `KioskRegistrationCardTest` | `Accept-Language` `en`/`ms`/`zh` fallback, unit-type document, placeholder rendering, version check on sign |

## Open questions

None.
