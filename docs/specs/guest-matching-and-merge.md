# Guest matching and merge

**Scope:** Port from [features.md](../features.md).
**Status:** Done

## Source in Estatell

Paths are relative to `../estatell/estatell/`.

- Docs `docs/11-guests/03-matching-and-merging.md`
- Code `app/Services/Guests/GuestMatcher.php`, `app/Actions/Guests/MergeGuests.php`
- Tests `tests/Feature/Guests/GuestMatchingTest.php`, `GuestMergeTest.php`

## What changes for short-term rentals

Roommah's existing direct and channel booking entry points resolve guests with both the normalized name and a matching email or phone. Ambiguous or contact-only matches create a separate profile for staff review. Guest merge covers Roommah's current profile fields, notes, documents, bookers and stay occupants. Issued registration card snapshots retain their original guest references.

## Behaviour

Staff see possible duplicates when looking up or booking a guest. Matching uses exact normalized name, date of birth, email, phone and blind-indexed documents, with matching reasons. Only staff with document access can match by document number. Authorized staff choose a survivor and confirm the merge on the guest page.

## Rules

- Name alone is weak. Name plus date of birth, phone, email and ID matches are strong suggestions. Return up to ten, strong first, then by number of reasons and name. Include blacklisted guests. Exclude merged or anonymized guests and guests outside the property.
- Normalize names without changing their display values. Drop accents, common surname particles and punctuation. Sort words. Treat matching email case-insensitively.
- Keep the survivor's populated profile fields. Fill empty fields from the duplicate and carry VIP and blacklist when applicable. Move notes and documents, repoint booker and occupant references, and eliminate duplicate unit occupants without losing their primary status.
- Retain the duplicate's name and forward link, clear the duplicate's other profile details, and flatten earlier merge links. Log counts and field names. Never log contact or document values.

## Data

`guests.merged_into_id` links to the surviving guest in the same property. Recompute existing `name_key` values for matching. All changes happen in one transaction. Ledger entries, payments and issued snapshots stay intact.

## Pages and routes

`POST /p/{code}/guests/matches` suggests matches, and `POST /p/{code}/guests/{guest}/merge` merges a selected duplicate. Links to merged guest pages redirect to the survivor.

## Tests

| Roommah test | Estatell test | Case |
| --- | --- | --- |
| `TestGuestMatchesRankAndScope` | `GuestMatchingTest.php` | Accents and names, strong matches, property isolation |
| `TestGuestMergeRepointsStaysAndMovesProfile` | `GuestMergeTest.php` | Repoint reservations, keep profile values and redirect |
| `TestBookingNeverReusesGuestByEmailAlone` | Roommah backlog | Shared email and a different name produce separate profiles |

## Open questions

None.
