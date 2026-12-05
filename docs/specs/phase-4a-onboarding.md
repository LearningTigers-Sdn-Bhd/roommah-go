# Phase 4a onboarding and go-live

**Scope:** Core, Port, and Adapt ([features](../features.md))

**Status:** Done

## Source

Paths are relative to `../estatell/estatell/`.

| Part | Reference docs |
| --- | --- |
| Owner sign-up and admin invitation | `docs/17-onboarding/01-account-creation.md` |
| Wizard and live gate | `docs/17-onboarding/02-wizard-steps.md`, `docs/17-onboarding/03-go-live.md` |
| Readiness and approval | `docs/17-onboarding/03-go-live.md` |
| Onboarding board and reminders | `docs/17-onboarding/04-engagement-and-admin-board.md` |
| Test drive | `docs/17-onboarding/06-test-drive.md` |

## What changes for short-term rentals

Guide the owner through property details, unit types, units, nightly rates, taxes, payment methods, check-in times, and house rules. Door locks and channels are optional. The wizard links to existing settings screens and resumes at the first unfinished step. Owners confirm settings on return. Country and currency follow property creation defaults, and owners can configure the time zone during setup. Owners can save their planned channels during setup. Channel connections open after go-live. Approval is required for each launch. Owners can edit pending properties, so approval rechecks readiness.

The test drive is a three-step sample walkthrough with a booking, folio and guest arrival preview. Partners, shared demo properties, and migration from an old system are outside Phase 4a.

## Behaviour

1. Sign-up creates a property, an account, and the first Owner membership in one transaction. A valid submission gives the same confirmation for a new or existing email. New owners sign in through the existing authentication flow and verify their email before accessing the property.
2. A platform admin can email a seven-day invitation to an ownerless property. The invitation grants its Owner role through the existing staff invitation flow. Acceptance proves control of the address.
3. The wizard opens at the first unfinished unlocked step. The owner saves configuration through settings and confirms each step. Review checks current data and shows incomplete steps, including changes since confirmation. Optional steps can be skipped.
4. An owner requests go-live when ready. A platform admin reviewing the application can approve it or send it back with a required reason. The property remains editable throughout setup, and rejected owners can correct and resubmit. The owner can withdraw a pending application.
5. The admin board shows the stage, progress and last activity. After 24 and 72 hours without progress, the first active, verified owner gets a reminder according to their notification preferences pointing to the next step. An owner idle for over 72 hours receives only the later reminder.
6. The test drive walks through a sample stay, folio and guest arrival. It uses sample data without property writes, integrations, guest communications or a reset job.

## Rules

- Property status follows onboarding → pending approval → live or rejected. Rejected properties can resubmit. Withdrawal returns pending approval to onboarding. Existing suspension rules still apply.
- A platform admin cannot review their own property. Every launch requires a review. Approval opens the business date on today's date in the property time zone. Historical entries and ledger data remain immutable.
- Go-live transitions record the actor in the activity log. Platform admins receive request email. The owner receives the decision and any rejection reason.
- Reminder stages reset on successful onboarding progress. The database prevents a second claim for the same property, reminder type and local calendar day. Live, suspended and pending approval properties are excluded.

## Data

- Properties hold onboarding start and activity timestamps, reminder stage and launch timestamp.
- Property onboarding confirmations record completed or skipped steps. Readiness is checked from the actual property settings and inventory.
- A property-scoped go-live review records each submission and decision. At most one review is pending per property.
- Reminder claims are property-scoped and unique by type and day.
- Channel choices store only the selected supported channel codes per property.

## Pages and routes

Staff paths below are relative to `/p/{code}`. A valid property membership is required and the route code is scoped before authorization.

| Method and path | Access |
| --- | --- |
| GET /register | Guest |
| POST /register | Guest, throttled |
| GET /email/verify | Signed-in account |
| GET /email/verify/{id}/{hash} | Signed-in account, signed link, throttled |
| POST /email/verification-notification | Signed-in account, throttled |
| GET, POST /admin/properties/{code}/owner-invitations | Platform admin, support two-factor policy |
| GET /onboarding | Verified property owner, `onboarding.manage` |
| GET /onboarding/{step} | Verified property owner, `onboarding.manage` |
| POST /onboarding/{step} | Verified property owner, `onboarding.manage` |
| POST /onboarding/go-live | Verified property owner, `onboarding.manage` |
| DELETE /onboarding/go-live | Verified property owner, `onboarding.manage` |
| GET /admin/properties/{code}/go-live | Platform admin |
| POST /admin/properties/{code}/go-live-decisions | Platform admin, support two-factor policy |
| GET /admin/onboarding | Platform admin |
| GET /onboarding/test-drive | Verified property owner, `onboarding.manage` |

### Live gate

The staff fence checks the current property status for these paths relative to `/p/{code}`. Property membership and each route’s existing permission and feature checks still apply.

| Method | Path |
| --- | --- |
| GET, POST | /night-audit |
| GET | /stays/create |
| POST | /stays |
| POST | /stays/{stay}/status |
| POST | /stays/{stay}/timeline-preview |
| PUT | /stays/{stay}/timeline |
| POST | /stays/{stay}/emails |
| GET | /stays/{stay}/registration-card |
| POST | /stays/{stay}/pre-check-in-link |
| POST | /stays/{stay}/concierge-link |
| POST | /stays/{stay}/payments |
| POST | /stays/{stay}/curlec-orders |
| POST | /stays/{stay}/payments/{payment}/refunds |
| POST | /stays/{stay}/payments/{payment}/voids |
| POST | /settings/channels/structure-sync |
| POST | /settings/channels/full-sync |
| POST | /settings/channels/connections |
| PUT | /settings/channels/connections/{connection}/mappings |
| POST | /settings/channels/connections/{connection}/activation |
| POST | /settings/channels/revisions/{revision}/retry |
| POST | /settings/door-locks/locks/{lock}/unlock |
| POST | /settings/door-locks/passcodes |
| POST | /settings/door-locks/passcodes/{passcode}/retry |
| POST | /stays/{stay}/passcodes/sync |
| POST | /stays/{stay}/passcodes/{passcode}/reveal |

Signed guest routes recheck status at request time. Paths in this table are relative to `/guest/{code}/stays/{stay}`.

| Method | Path |
| --- | --- |
| GET | Base stay link |
| GET, POST | /pre-check-in |
| POST | /pre-check-in/documents |
| GET | /registration-card |
| POST | /registration-card/sign |

Callbacks at `POST /api/webhooks/channex` and `POST /api/webhooks/curlec/test` resolve the property before processing. Scheduled night audits, pre-arrival emails, channel work and passcode issuance also check status. Curlec may settle existing orders and refunds while a previously live property is suspended. During setup, lock revocation and channel deactivation remain available for safety.

## Tests

Reference test paths are relative to `tests/Feature/Onboarding/` unless otherwise noted.

| Roommah case | Reference test |
| --- | --- |
| Guest signup, duplicate submission, verification, access to settings | `RegisterPropertyOwnerTest.php`, `OnboardingFenceTest.php` |
| First-owner invitation and shared staff invitation expiry | `CompleteOwnerSetupTest.php`, `SendOwnerSetupLinkTest.php` |
| Resume, step prerequisites, cross-property access, settings validation | `OnboardingStepRequestTest.php`, `OnboardingProgressTest.php`, `SaveBasicRateTest.php` |
| Live fence and launch date | `GoLiveTest.php`, `../NightAudit/NightBeforeGoLiveTest.php` |
| Submit, withdraw, approve and reject with audit trail | `GoLiveApprovalTest.php` |
| Admin-only board and reminder stages, eligibility and deduplication | `OnboardingBoardTest.php`, `SendOnboardingRemindersTest.php` |
| Test drive has access control and leaves production data untouched | `docs/17-onboarding/06-test-drive.md` |
