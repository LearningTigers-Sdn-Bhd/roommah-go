# Phase 4b — Direct booking

**Scope:** Port (see [feature inventory](../features.md))

**Status:** Done

## Reference docs and tests

Paths are relative to `../estatell/estatell/`.

| Area | Reference docs | Reference tests |
| --- | --- | --- |
| Feature gate and settings | `docs/29-booking-engine/01-overview.md`, `docs/29-booking-engine/07-settings-and-permissions.md` | `tests/Feature/BookingEngine/BookingWebsiteGeneralTest.php`, `tests/Feature/Admin/BookingEngineModeTest.php` |
| Search and pricing | `docs/29-booking-engine/02-api.md` | `tests/Feature/BookingEngine/BookingOffersApiTest.php`, `tests/Feature/BookingEngine/BookingPricingApiTest.php` |
| Holds | `docs/29-booking-engine/03-checkout-and-hold.md` | `tests/Feature/BookingEngine/BookingHoldApiTest.php` |
| Curlec | `docs/29-booking-engine/04-payment.md` | `tests/Feature/BookingEngine/CurlecPaymentTest.php` |
| Guest cancellation | `docs/29-booking-engine/05-cancel-and-refund.md`, `docs/06-catalogues/06-room-revenue.md` | `tests/Feature/BookingEngine/CancelBookingOnlineTest.php` |
| Content and microsite | `docs/29-booking-engine/06-content-registries.md`, `docs/29-booking-engine/08-microsite.md`, `docs/05-rooms/01-room-types.md` | `tests/Feature/BookingEngine/BookingContentApiTest.php`, `tests/Feature/BookingEngine/BookingWebsiteDesignTest.php` |
| API client | `docs/29-booking-engine/09-api-only-mode.md`, `docs/28-api-access/04-booking-engine-microsite.md` | `tests/Feature/BookingEngine/BookingApiOnlyTest.php`, `tests/Feature/ApiAccess/BookingClientAccessTest.php`, `tests/Feature/ApiAccess/BookingClientIdempotencyTest.php` |
| Local checks | `docs/29-booking-engine/10-local-dev-microsite.md` | Fake Curlec calls and signed webhook delivery through the feature harness |

## What changes for short-term rentals

Roommah hosts the guest site in the same application. One hold can contain multiple units for the same dates. Each confirmed unit has its own Roommah stay and folio. The hosted site and booking API use shared content and galleries on the unit types guests can buy. Commission fees and general-purpose API clients and webhooks are outside this phase.

## Behaviour and rules

- Public sales require a live property, the default-off BookingEngine flag, and a published booking channel. Guest management remains available after unpublishing.
- Search up to six months ahead, for up to 30 nights. Count guests against unit-type limits. Rate restrictions apply to online guests.
- Quote on the server using existing nightly rates, restrictions, occupancy and taxes. Use the property country when nationality is missing from the search. The hold uses the guest’s actual nationality. Room charge MYR 400 plus 8% tax is MYR 432 online. A MYR 20 nightly foreign-only tax collected at check-in adds MYR 40 at the property for two nights.
- The hold and the final pre-payment step compare the accepted quote version with current prices and terms. A change returns the new quote for acceptance. Once checkout opens, the payment and stored nightly prices both use the guest’s accepted quote. Round to two places, half away from zero.
- Hold for 20 minutes. Lock all affected unit types in ascending order and reserve one distinct unit per line. The basket succeeds or fails as a whole. Active holds reduce availability and feed the channel ARI path. Release and scheduled expiry return all held inventory.
- Curlec uses separate test and live credentials. One open order per hold. The browser return verifies Curlec’s signature and shows that the payment is being verified. The webhook verifies the captured order, amount and currency, then posts through the existing ledger. MYR 200 must match 20,000 sen in MYR. A basket of two MYR 200 units produces one MYR 400 Curlec order and two MYR 200 folio payments. Round percentage deposits up to the next sen so a positive percent on a positive total is never `0.00`; a 0% deposit still gives `0.00` and uses the no-payment confirmation path. Allocate a basket percentage deposit in line order by rounding the running total up and subtracting prior shares so line deposits sum exactly to the basket deposit.
- A late successful payment confirms if the property can still assign a unit. When the full basket no longer fits, Roommah records unassigned, cancelled stays to trace the payment and uses the shared Curlec refund flow to return the full charge. The guest and reservation staff get an update.
- Cancel before the property’s local arrival date. Keep a snapshot of the tiered cancellation policy the guest accepted and apply current taxes to the fee. Use the step with the greatest threshold the guest meets. Below the final threshold, use the final step. A zero step is free. Fixed charges apply once per unit. Percentage charges may use the first night or all nights. Cancel a basket together and submit one Curlec refund with per-folio allocations. For example, a MYR 200 payment less a 50% fee of MYR 100 and MYR 8 tax leaves MYR 92 refundable. The guest confirms the refund shown before the cancellation writes anything. Reuse Curlec pending, failed and processed settlement.
- Platform admins manage shared amenity categories and entries. Properties choose property amenities, unit-type amenities and approved nearby places. A proposed place is visible only to its property until approval. Rejection hides it across all properties, clears local overrides and notifies each linked property’s first active owner. Retired amenities stay on existing selections until removed.
- Each sellable unit type has an ordered gallery. Staff can upload JPEG, PNG and WebP images up to 2 MB, describe them and hide them. The public site and content API show up to 12 enabled images per gallery. Gallery assets require a published property and a bookable unit type.
- Browser checkout and API responses expose only guest data needed for the transaction. Manage links last 210 days and are signed for one booking. Guests can recover a link using the booking code and booker email. Property API clients store a digest, allow exact saved HTTPS origins, and update the last-use timestamp. Replacing a token or leaving API-only mode immediately revokes the old token.

## Data

Property settings, client, held inventory and site content use relational columns and property IDs. Hold guest details are encrypted. The booking stores accepted cancellation steps in relational rows and links its held units to their stays. A grouped refund stores one Curlec request with one allocation per original payment. Global registry records are shared, and per-property and unit-type links control what is visible. Photos are scoped to their property and unit type. The shared gateway tables own payment settlement and refund records. Existing sequences and audit actions number and log postings.

## Pages and routes

The staff prefix is `/p/{code}/settings/booking-website`. The public API prefix is `/api/booking/{code}` and the public microsite is `/book/{code}`. API limits are per IP and property for hosted traffic and per client and property for API clients.

| Method and path | Auth | Requests/minute | Permission |
| --- | --- | --- | --- |
| GET staff prefix | Staff session | — | booking-website.manage |
| PUT staff prefix | Staff session | — | booking-website.manage |
| PUT staff prefix + `/publication` | Staff session | — | booking-website.publish |
| PUT staff prefix + `/payment-mode` | Staff session | — | booking-website.payment-mode |
| GET, POST, DELETE staff prefix + `/client` | Staff session | — | booking-website.api |
| PUT `/admin/properties/{code}/booking-engine-mode` | Admin session and support 2FA | — | Platform admin |
| POST staff prefix + `/content` | Staff session | — | booking-website.manage |
| PUT staff prefix + `/content/{item}` | Staff session | — | booking-website.manage |
| PUT staff prefix + `/rate-plans/{plan}` | Staff session | — | booking-website.manage |
| POST staff prefix + `/hero` | Staff session | — | booking-website.manage |
| GET, PUT staff prefix + `/cancellation-policy` | Staff session | — | booking-website.manage |
| GET staff prefix + `/registry` | Staff session | — | booking-website.manage |
| PUT staff prefix + `/registry/{entry}` | Staff session | — | booking-website.manage |
| POST staff prefix + `/registry/nearby` | Staff session | — | booking-website.manage |
| GET, POST staff prefix + `/units/{unitType}/photos` | Staff session | — | booking-website.manage |
| PUT staff prefix + `/units/{unitType}/photos/{photo}` | Staff session | — | booking-website.manage |
| GET staff prefix + `/units/{unitType}/photos/{photo}/image` | Staff session | — | booking-website.manage |
| PUT staff prefix + `/units/{unitType}/amenities/{entry}` | Staff session | — | booking-website.manage |
| GET `/admin/booking-registry` | Admin session | — | Platform admin |
| POST `/admin/booking-registry/entries` | Admin session and support 2FA | — | Platform admin |
| PUT `/admin/booking-registry/entries/{entry}` | Admin session and support 2FA | — | Platform admin |
| POST `/admin/booking-registry/categories` | Admin session and support 2FA | — | Platform admin |
| PUT `/admin/booking-registry/categories/{category}` | Admin session and support 2FA | — | Platform admin |
| GET `/book/{code}/units/{unitType}/photos/{photo}` | Published property | 60 | — |
| GET `/book/{code}` | Public | 60 | — |
| GET `/book/{code}/image` | Public | 60 | — |
| GET API prefix | Public hosted mode or booking bearer | 120 | Booking scope in API-only mode |
| GET API prefix + `/availability` | Public hosted mode or booking bearer | 120 | booking scope in API-only mode |
| POST API prefix + `/quote` | Public hosted mode or booking bearer | 120 | booking scope in API-only mode |
| POST API prefix + `/bookings/find` | Booking code and booker email; booking bearer in API-only mode | 10/minute and 10 per 5 minutes per IP | Booking scope in API-only mode |
| POST API prefix + `/holds` | Public hosted mode or booking bearer | 30 | booking scope in API-only mode |
| GET, DELETE API prefix + `/holds/{hold}` | Hold secret, booking bearer in API-only mode | 60 | booking scope in API-only mode |
| POST API prefix + `/holds/{hold}/payment` | Hold secret, booking bearer in API-only mode | 10 | booking scope in API-only mode |
| POST API prefix + `/holds/{hold}/confirm` | Hold secret, booking bearer in API-only mode | 30 | Booking scope in API-only mode |
| GET API prefix + `/holds/{hold}/cancellation` | Booking bearer and hold secret | 30 | Booking scope in API-only mode |
| POST API prefix + `/holds/{hold}/cancellation` | Booking bearer and hold secret | 10 | Booking scope in API-only mode |
| POST API prefix + `/payment-return/{hold}` | Expiring signed URL and Curlec checkout signature | 30 | — |
| GET `/book/{code}/payment-return/{hold}` | Expiring signed URL | 30 | — |
| GET `/book/{code}/manage/{hold}` | Expiring signed URL | 30 | — |
| POST `/book/{code}/manage/{hold}/cancellation` | Expiring signed URL | 10 | — |
| OPTIONS API prefix and child routes | Saved origin | 120 | — |
| POST `/api/webhooks/curlec` | Live webhook signature | 120 | — |
| POST `/api/webhooks/curlec/test` (existing route) | Test webhook signature | 120 | — |
| PUT `/admin/properties/{code}/features/booking-engine` (existing route) | Admin session and support 2FA | — | Platform admin |

Booking API routes also share a 240/minute ingress limit per property and IP. API clients share 120 requests/minute per property and token within that ingress limit. Hold reads and releases share a bucket.

## API-only client and local checks

Enable Booking website on the admin property list, switch to API only, and ask the property owner to issue a token. Use `Authorization: Bearer <token>` on the API routes. Keep the token on the client’s server whenever possible. Browser requests can use an explicitly registered HTTPS origin.

Use availability to discover a unit type and rate plan. Post arrival, departure, and nationality with a `lines` array. Each line contains `unit_type_id`, `rate_plan_id`, `adults` and `children`. Existing single-unit clients can continue to send those four fields at the root. Send the returned `quote_version`, lead guest details, and a unique `Idempotency-Key` when creating a hold. Reuse the key if that same request needs retrying. Use the returned hold token in hold URLs. Pass the current `quote_version` to payment or free confirmation. A `price_changed` response includes the updated quote. Display it and continue only after acceptance.

The property content endpoint returns `unit_galleries` keyed by `unit_type_id`, with ordered photos and amenity names. The availability offers use the same unit type ID.

Curlec checkout takes the returned key ID, order ID, currency, amount in sen and callback URL. Treat a browser return as pending verification. Read the hold to receive the signed manage URL after settlement. The staff API settings page shows the last use and rotates or revokes the token. [Curlec Standard Checkout](https://curlec.com/docs/payments/payment-gateway/web-integration/standard/integration-steps/) describes the client options.

Configure keys using `CURLEC_TEST_*` and `CURLEC_LIVE_*` from the environment example. The feature tests fake both gateway requests and signed webhook delivery. The test-key checkout flow can be exercised on a deployed property with the test webhook configured. Local tests need no additional web server.

## Tests

| Roommah test | Reference case |
| --- | --- |
| `TestBookingWebsitePermissionsAndGate` | Property feature and publish gate, staff permissions and tenant isolation |
| `TestBookingQuotesSplitTaxesAndRejectStaleAcceptance` | MYR 432 online, MYR 40 collected at the property, and repricing before a hold |
| `TestBookingHoldReservesAndExpiresInventory`, `TestBookingConcurrentHoldsForLastUnit` | Expiry returns inventory and overlapping guests compete for the last unit |
| `TestBookingCurlecChargesServerTotalAndPostsOnce` | 20,000-sen payment, amount/currency check, one order, replayed events and signed management |
| `TestBookingCurlecRequotesBeforePaymentAndHandlesLateSettlement` | Accept changed price and refund when a late payment has no unit |
| `TestBookingCancellationKeepsSavedTermsAndRefunds92` | MYR 108 fee including tax and MYR 92 refund |
| `TestBookingClientIsPropertyScopedAndRevocable` | Property-specific token, origin restrictions, last use and revocation |
| `TestBookingClientConfirmsAndCancelsItsOwnFreeBooking` | Client hold replay, free confirmation and scoped cancellation |
| `TestBookingCurlecLiveDepositAndSignedBrowserReturn` | Live deposit, signed browser return and webhook mode isolation |
| `TestBookingBasketCharges400OnceAndRefunds184AcrossFolios` | One MYR 400 provider charge, two MYR 200 payments, and one MYR 184 refund with two MYR 92 allocations |
| `TestBookingBasketLatePaymentRefundsTheWholeBasket` | Late settlement with only part of the basket available |
| `TestBookingFixedCancellationUsesSavedNoticeThreshold` | Fixed MYR 100 fee plus tax leaves MYR 92 refundable. A MYR 200 fee plus tax exceeds the payment |
| `TestBookingRegistrySharesApprovedPlacesAndKeepsLocalDetails` | Private proposals, approval, property-specific details and rejection |
| `TestBookingRegistryKeepsRetiredAmenityOnlyOnExistingProperties` | Existing amenity selections survive retirement until removed |
| `TestBookingGalleryValidatesUploadsAndPublishesOnlySelectedPhotos`, `TestBookingContentStaffRoutesEnforcePermissionsAndPropertyScope` | MIME validation, ordering, visibility and tenant isolation |

## Deployment verification

- Test and live paths are verified with the existing Curlec HTTP and queue fakes. A real bank return and live capture need a deployed property with provider credentials.

See [decisions](../decisions.md) for implementation choices.
