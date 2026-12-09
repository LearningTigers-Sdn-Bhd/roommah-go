# Outgoing webhooks

**Scope:** Port

**Status:** Done

## Source in Estatell

Paths are relative to the Estatell checkout.

- Docs: `docs/32-webhooks/01-outgoing-webhooks.md`
- Code: `app/Actions/Webhooks/`, `app/Jobs/{BroadcastWebhookJob,DeliverWebhookJob}.php`, `app/Enums/WebhookEvent.php`, and `app/Services/Webhooks/Payloads/`
- Tests: `tests/Feature/Webhooks/{AdminWebhooksTest,WebhookDeliveryTest,WebhookTriggerTest}.php`

## What changes for short-term rentals

Each endpoint belongs to one property. Property owners manage it under that property's Settings. Support sessions cannot access it. Roommah uses its own header names and translates rooms and booking units to Roommah units and stays. Staff turn endpoints off to preserve delivery history.

## Behaviour

- Property owners can list, create, edit, enable, disable and rotate endpoints. The signing secret is shown once after creation or rotation. Each endpoint has at least one subscription.
- Staff can send made-up data for any subscribed event, even when the endpoint is off. They can inspect the delivery log, individual attempts and payload, and retry a failed or refused delivery when the endpoint is active.
- Payloads have `id`, `event`, `version`, `occurred_at`, `test`, `property` and `data`. The occurrence time uses the property's time zone. Explicit payload fields keep identity documents, scans, tax details, guest notes and blacklist reasons out. Anonymized guests send only their identifier. Delivery details hide stay link credentials and door codes.

| Group | Events |
| --- | --- |
| Booking | `booking.created`, `booking.updated`, `booking.cancelled`, `booking.no_show` |
| Stay | `stay.checked_in`, `stay.checked_out`, `stay.welcome_ready` |
| Payment | `payment.received`, `payment.refunded`, `folio.closed` |
| Guest | `guest.created`, `guest.updated`, `guest.merged`, `guest.anonymized` |
| Housekeeping | `room.cleaned`, `room.maintenance_flagged` |
| Operations | `night_audit.completed`, `channel.alert` |
| AI assistant | `ai.escalated` |

Domain actions produce events for successful changes. Payment voids, undo check-in, guest VIP and blacklist changes, and clearing a maintenance flag do not send events. The AI assistant dispatches `events.AIEscalated` from the transaction that first escalates a thread. The webhook listener records the event in that transaction. The AI assistant branch supplies the producer.

## Rules

- Send an HTTPS POST after the source transaction commits. Use a 10-second timeout, reject non-public DNS answers and IP addresses, and refuse redirects. Connect to a checked address while retaining the original host for TLS.
- Sign the exact transmitted bytes. Send `X-Roommah-Event`, `X-Roommah-Delivery`, `X-Roommah-Timestamp` (Unix seconds), and `X-Roommah-Signature` (`sha256=` and hex HMAC-SHA256 of `{timestamp}.{body}`). A retry preserves the event ID and body.
- A 2xx succeeds. A 3xx, a blocked address, or a 4xx other than 408 or 429 refuses delivery. Retry 408, 429, 5xx and network failures after 1 minute, 5 minutes, 30 minutes and 2 hours. End after five attempts.
- A success clears the endpoint's failure window. A failed attempt at least three days after the first uninterrupted failure turns an active endpoint off and records a reason. Turning the endpoint back on clears the warning and reason. Property owners receive an email and an in-app notification when the endpoint is disabled.
- Keep delivery history for 30 days. Unsent records are recoverable when the queue is unavailable. Receivers should deduplicate by event ID and reject signatures with timestamps older than five minutes.
- Manual retry gives a failed or refused delivery one more attempt. A queued event whose endpoint URL changed stays in the log and is marked failed.
- Welcome waits up to 20 minutes for a door PIN and sends a null PIN after that. Booking changes for the same booking within one transaction share the final snapshot.

## Data

- `webhook_endpoints` stores the property, name, HTTPS URL, encrypted signing secret, active switch, failure window and automatic disable details.
- `webhook_endpoint_events` stores subscriptions with one row per endpoint and event.
- `webhook_deliveries` stores the property, endpoint, unique event ID per endpoint, frozen JSON body, status, attempt count and retry timing. The exact JSON is encrypted in a text column for byte-stable signatures.
- `webhook_delivery_attempts` stores the result, elapsed time and timestamp of each HTTP attempt. Responses are logged by status only.

## Pages and routes

`/p/{code}/settings/webhooks` contains the endpoint list and forms. The Deliveries tab and delivery detail have their own routes. Nested resources handle test sends, signing secret rotation and manual retries.

## Tests

| Roommah coverage | Estatell test | Case |
| --- | --- | --- |
| `endpoints_test.go` | `AdminWebhooksTest.php` | Authorization, property isolation, validation, subscriptions, one-time secrets, reactivation, samples and delivery history |
| `delivery_test.go` | `WebhookDeliveryTest.php` | Fan-out, rollback, signatures, backoff, refusal, terminal failure, auto-disable and retention |
| `events_test.go` | `WebhookTriggerTest.php` | Booking, guest privacy and event emission |
| `integrations/outgoingwebhooks/client_test.go` | `AdminWebhooksTest.php`, `WebhookDeliveryTest.php` | HTTPS and redirects. Roommah also checks non-public IP addresses and DNS answers |

## Open questions

None.
