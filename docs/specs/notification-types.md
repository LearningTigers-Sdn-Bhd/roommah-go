# Notification Types

## Estatell reference

- Docs: `../estatell/estatell/docs/04-notifications/01-notification-types.md`, `02-user-preferences.md`, `03-mail-log.md`, `05-in-app-notifications.md`
- Code: `../estatell/estatell/app/Enums/NotificationType.php`, `../estatell/estatell/app/Notifications/`
- Tests: `../estatell/estatell/tests/Feature/Notifications/`

## Scope

Complete Roommah's property staff notification registry and channel rules so every Estatell notification type whose source feature already exists in Roommah is defined, wired, stored in `notification_preferences`, and displayed with accurate channel and opt-out rules in `Settings/Notifications.tsx`.

## Comparison matrix (Estatell vs Roommah)

### Ported and wired in this change

| Estatell type | Roommah `models.NotificationType` | Channels | Mandatory? | Trigger location |
| --- | --- | --- | --- | --- |
| `night_audit_exceptions` | `NotifNightAuditExceptions` (`night_audit_exceptions`) | Mail + In-app | Yes (mail + in-app) | `actions/ledger/night_audit.go` when `totalExceptions > 0` |
| `night_audit_failed` | `NotifNightAuditFailed` (`night_audit_failed`) | Mail + In-app | Yes (mail + in-app) | `actions/ledger/night_audit.go` `failNightAudit` |
| `online_booking_received` | `NotifOnlineBookingReceived` (`online_booking_received`) | Mail + In-app | No | `actions/booking/confirmation.go` `sendDirectBookingConfirmation` |
| `online_booking_cancelled` | `NotifOnlineBookingCancelled` (`online_booking_cancelled`) | Mail + In-app | No | `actions/booking/cancellation.go` `sendBookingCancellation` |
| `go_live_approved` | `NotifGoLiveApproved` (`go_live_approved`) | Mail + In-app | Yes (mail + in-app) | `actions/onboarding/mail.go` `queueGoLiveDecisionMail` |
| `go_live_rejected` | `NotifGoLiveRejected` (`go_live_rejected`) | Mail + In-app | Yes (mail + in-app) | `actions/onboarding/mail.go` `queueGoLiveDecisionMail` |
| `self_checked_in` | `NotifSelfCheckedIn` (`self_checked_in`) | In-app only | No | `actions/kiosk/checkin.go` `CheckInStay` |
| `walk_in_booked` | `NotifWalkInBooked` (`walk_in_booked`) | In-app only | No | `actions/kiosk/walkin.go` `persistWalkInStayTx` |
| `einvoice_rejected` | `NotifEInvoiceRejected` (`einvoice_rejected`) | In-app only | No | `actions/einvoice/process.go` `reject` |
| `go_live_requested` (platform/partner mail) | `actions/onboarding/mail.go` `queueGoLiveRequestMail` | Mail | Yes | Now notifies active partner users when `prop.PartnerID != nil` as well as platform admins |

### Already present in Roommah (now all registered in `AllNotificationTypes()` and `notification_preferences` CHECK)

| Estatell type | Roommah `models.NotificationType` | Channels | Mandatory? | Notes |
| --- | --- | --- | --- | --- |
| `booking_created` | `NotifBookingCreated` | Mail + In-app | No | Staff-created stays |
| `room_assigned` | `NotifCleaningAssigned` (`cleaning_assigned`) | Mail + In-app | No | Roommah unit/cleaning naming |
| `room_needs_maintenance` | `NotifUnitNeedsMaintenance` (`unit_needs_maintenance`) | Mail + In-app | No | Roommah unit naming |
| `pre_check_in_completed` | `NotifPreCheckInCompleted` | Mail + In-app | No | Guest pre-check-in signed |
| `night_audit_completed` | `NotifNightAuditCompleted` | Mail + In-app | No | Clean night audit close |
| `channel_booking_received` | `NotifChannelBookingReceived` | Mail + In-app | No | Channex new booking |
| `channel_booking_cancelled` | `NotifChannelBookingCancelled` | Mail + In-app | No | Channex cancellation |
| `channel_overbooking` | `NotifChannelOverbooking` | Mail + In-app | Yes | Channex overbooking |
| `channel_booking_not_matched` | `NotifChannelAlert` (`channel_alert`) | Mail + In-app | Yes | Unmapped OTA room/rate |
| `portal_booking_created` | `NotifPortalBookingCreated` | Mail + In-app | No | Added to `AllNotificationTypes()` & CHECK |
| `portal_booking_cancelled` | `NotifPortalBookingCancelled` | Mail + In-app | No | Added to `AllNotificationTypes()` & CHECK |
| `portal_cancellation_requested` | `NotifPortalCancellationRequested` | Mail + In-app | No | Added to `AllNotificationTypes()` & CHECK |
| `payment_slip_received` | `NotifPaymentSlipReceived` | Mail + In-app | No | Added to `AllNotificationTypes()` & CHECK |
| `door_key_failed` | `NotifDoorLockFailed` (`door_lock_failed`) | Mail + In-app | No | TTLock failure |
| `guest_request_received` | `NotifGuestRequestOpened` (`guest_request_opened`) | Mail + In-app | No | Guest request submitted |
| `guest_request_assigned` | `NotifGuestRequestAssigned` | Mail + In-app | No | Staff assigned to request |
| `online_refund_needs_attention` | `NotifOnlineRefundAttention` | Mail + In-app | Yes | Curlec refund refusal |
| `accounting_sync_failed` | `NotifAccountingSyncFailed` | Mail + In-app | In-app mandatory | Bukku journal failure |
| `onboarding_reminder` | `NotifOnboardingReminder` | Mail + In-app | No | Stalled setup reminder |
| `webhook_endpoint_disabled` | `NotifWebhookEndpointDisabled` | Mail + In-app | Yes | Auto-disabled webhook endpoint |
| `ai_key_failing` | `NotifAIKeyFailing` | Mail + In-app | In-app mandatory | OpenAI key rejected |
| `ai_cap_nearly_reached` | `NotifAICapNearlyReached` | Mail + In-app | No | 80% monthly cap warning |
| `ai_thread_escalated` | `NotifAIThreadEscalated` | Mail + In-app | No | Guest AI chat handover |
| `support_access_used` | `NotifSupportCorrection` (`support_money_correction`) | In-app only | Yes | Added to `AllNotificationTypes()` & CHECK |
| `nearby_place_removed` | `NotifNearbyPlaceRemoved` | In-app only | Yes | Added to `AllNotificationTypes()` & CHECK |

### Guest, auth, platform, and partner emails already implemented outside `NotificationType`

- Auth & account: email verification, password reset, new-device sign-in code, staff invitation, owner portal magic link, partner invitation (`mails/`).
- Guest stay emails: booking confirmation, pre-arrival reminder, check-in details, receipt, cancellation, pre-check-in link, agent payment reminders (`actions/ledger/emails.go`, `actions/booking/`).

### Not applicable in Roommah (deferred / feature not built)

| Estatell notification | Reason not applicable yet |
| --- | --- |
| `channel_removal_blocked` | Roommah does not have Channex auto-removal (`ChannelRemovalJob`). |
| `dorm_strategy_changed` | Native dorm switching is gated off pending Channex staging verification (`actions/channels/dorm_strategy.go`). |
| `check_out_requested` | Concierge guest self-checkout request workflow is not built yet. |
| `refund_requested` | Concierge guest refund request workflow is not built yet. |
| `ConciergeWalkInConfirmed` | Concierge walk-in flow is not built yet. |
| `PosDigitalReceipt`, `PosLowStockAlert`, `PosPaymentUnapplied`, `PosPinInvitation`, `PosRefundNeedsEInvoiceNote` | POS / Native POS modules are not built yet. |
| `OnlinePaymentNeedsAttention` (platform admin) | Curlec payment failure settlement alert for platform admins is deferred; property refund failures already alert via `online_refund_needs_attention`. |

## Acceptance criteria

- Every type in `models.AllNotificationTypes()` can be stored in `notification_preferences` without violating `notification_preferences_notification_type_check`.
- Mandatory notification channels ignore opt-out attempts both on save (`SaveNotificationPreferences`) and on delivery (`LoadUserNotificationPreference`).
- In-app-only notification types never send email even if `mail_enabled` is submitted as `true`.
- Night audit dispatches `night_audit_exceptions` when `totalExceptions > 0` and `night_audit_failed` on failure.
- Direct booking confirmation dispatches `online_booking_received`; cancellation dispatches `online_booking_cancelled`.
- Go-live approval/rejection records `go_live_approved`/`go_live_rejected` in-app notifications and mail log entries for property owners; go-live request notifies partner users when `PartnerID` is set.
- Kiosk check-in, kiosk walk-in, and MyInvois e-invoice rejection record `self_checked_in`, `walk_in_booked`, and `einvoice_rejected` in-app notifications.
