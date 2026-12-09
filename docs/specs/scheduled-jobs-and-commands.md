# Scheduled Jobs and Commands

## Estatell reference

- Schedule: `../estatell/estatell/routes/console.php`
- Commands: `../estatell/estatell/app/Console/Commands/`
- Jobs: `../estatell/estatell/app/Jobs/`
- Retention actions: `App\Actions\Guests\PurgeExpiredIdentityScans`, `App\Actions\Notifications\PruneMailEvents`, `App\Actions\Notifications\PruneNotifications`, `App\Actions\BookingEngine\PurgeBookingHoldGuestDetails`

## Scope

Compare every scheduled task, console command, and background job in Estatell against Roommah. Port the remaining scheduled retention and pruning tasks whose source features already exist in Roommah, register them as runnable CLI commands in `commands/commands.go` and scheduled entries in `commands/schedule.go`, and document all mapped and non-applicable items.

## Ported in this change

| Estatell task | Roommah command & action | Schedule | Rules |
| --- | --- | --- | --- |
| `PurgeExpiredIdentityScans` | `guests:purge-expired-scans` (`ledger.PurgeExpiredIdentityScans`) | Daily 03:30 (`OnOneRunner`, `WithoutOverlapping`) | Uses `property_settings.id_document_retention_days`; skips properties with `NULL`; deletes private front/back scan files and clears paths while keeping document rows and encrypted numbers; logs `guest.document_scans_purged` per guest without PII; one property error does not block others |
| `PruneMailEvents` | `notifications:prune-mail-logs` (`core.PruneMailLogs`) | Daily 03:45 (`OnOneRunner`, `WithoutOverlapping`) | Deletes `mail_logs` rows where `queued_at < now - 90 days` |
| `PruneNotifications` | `notifications:prune` (`core.PruneStaffNotifications`) | Daily 04:00 (`OnOneRunner`, `WithoutOverlapping`) | Deletes `staff_notifications` where `read_at < now - 90 days` or `created_at < now - 365 days` |
| `PurgeBookingHoldGuestDetails` | `booking:purge-hold-guest-details` (`booking.PurgeBookingHoldGuestDetails`) | Daily 03:50 (`OnOneRunner`, `WithoutOverlapping`) | Clears `guest_details` and `guest_ip_digest` on `expired` or `confirmed` holds older than 30 days; keeps `held` holds intact |

## Already implemented in Roommah (mapped from Estatell)

| Estatell command / job | Roommah command / job | Schedule / trigger |
| --- | --- | --- |
| `night-audit:dispatch-scheduled`, `RunNightAuditJob`, `PostRoomChargesJob`, `NotifyNightAuditResultJob` | `night-audit:run` (`ledger.RunScheduledNightAudits`) | Hourly |
| `SendStayPreArrivalEmail` / pre-arrival reminder | `stays:send-pre-arrival` (`ledger.QueuePreArrivalEmails`) | Daily 09:00 |
| `channels:full-sync`, `AutoSyncChannelStructureJob`, `SyncChannelAvailabilityJob`, `SyncChannelRatesJob` | `channels:full-sync` + `jobs.SyncChannelStructure` / `jobs.FlushChannelARI` | Daily 03:00 + queued |
| `channels:pull-revisions` | `channels:pull-revisions` (`channels.PullAllPendingRevisions`) | Every 5 minutes |
| `ExpireBookingHolds` | `booking:expire-holds` (`booking.ExpireBookingHolds`) | Every minute |
| `ResendWaitingOnlineRefunds`, `SendOnlineRefundJob` | `booking:submit-refunds` (`booking.SubmitQueuedBookingRefunds`) | Every minute |
| `ExpireDoorCredentials`, `SweepExpiredKeyportLeases` | `door-locks:expire` (`doorlocks.ExpireOldPasscodes` + `doorlocks.SweepAllKeyportJobs`) | Every 5 minutes |
| `agent-payments:send-reminders` | `agent-payments:send-reminders` | Every 15 minutes |
| `onboarding:send-reminders` | `onboarding:send-reminders` | Hourly |
| `RecordDueCommissions` | `commissions:record` | Hourly |
| `GenerateDraftVouchers` | `commissions:vouchers` | Daily 22:00 |
| `MonthlyConsolidationJob`, `RefreshEInvoiceStatusJob` | `einvoices:consolidate` + `einvoices:recover` + `jobs.ProcessEInvoice` | Last day of month 20:00 / Every 5 minutes |
| Bukku journal push/recovery jobs | `accounting:recover` + `jobs.PushAccountingJournal` | Hourly + queued |
| `PruneSignInEvents` | `sign-ins:prune` | Daily 03:40 |
| `support:sweep` (expired grants) | `support:sweep` | Every minute |
| `PruneIdempotencyKeys` | `api-idempotency:prune` | Daily 03:45 |
| `BroadcastWebhookJob`, `PruneWebhookDeliveries` | `webhooks:recover` + `webhooks:prune` + `jobs.DeliverOutgoingWebhook` | Every 5 minutes / Daily 03:55 |
| `CloseQuietAiThreads`, `PurgeAiMessageText` | `ai-assistant:close-quiet-threads`, `ai-assistant:purge-messages` | Daily 03:25 / 03:35 |
| `ReleaseExpiredKioskHolds` | `kiosk:release-expired-holds` | Every minute |
| `ai:eval` | `ai:eval` (`commands/ai_eval.go`) | Manual CLI |
| `SendStayWelcomeJob`, `SendStayCheckOutEmailJob`, `SendStayConfirmationJob` | `jobs.SendStayWebhookWelcome`, `ledger.QueueGuestEmail` | Event-driven / queued |

## Not applicable in Roommah (with reasons)

| Estatell command / job | Reason not applicable |
| --- | --- |
| `BillWastaysCompaniesCommand`, `FetchWastaysBundleCommand`, `GoLiveWastaysCommand`, `ImportWastaysArCommand`, `ImportWastaysCatalogueCommand`, `ImportWastaysCompaniesCommand`, `ImportWastaysInventoryCommand`, `PurgeWastaysBundlesCommand`, `ReplayWastaysCommand` | Wastays migration is out of scope for Roommah (Decision 46). |
| `CheckPosLowStockCommand` (`pos:check-low-stock`) | Native POS module is not built yet. |
| `CreateMicrositeClientCommand` (`booking-engine:create-microsite-client`) | Roommah hosts the microsite directly at `/book/{code}` without a separate external microsite service; per-property API-only booking tokens are created via staff settings (`actions/booking/clients.go`). |
| `ChannelRemovalJob` | Channex auto-removal flow is not built yet. |
| `horizon:snapshot` | PHP Laravel Horizon only; Roommah uses Laravel for Go's Postgres queue. |
| `db:create-test` | PHPUnit test DB helper; Roommah uses Go `laraveltest.RefreshDatabase`. |

## Acceptance criteria

- All 4 new commands are registered in `commands.All` and scheduled in `commands.Schedule` with `OnOneRunner().WithoutOverlapping()`.
- `PurgeExpiredIdentityScans` deletes only scan files past `id_document_retention_days`, skips properties without a retention window, preserves encrypted ID numbers, logs `guest.document_scans_purged` without PII, and is idempotent.
- `PruneMailLogs` deletes only `mail_logs` older than 90 days and is idempotent.
- `PruneStaffNotifications` deletes read notifications older than 90 days and all notifications older than 365 days, keeping recent read and unread notifications intact.
- `PurgeBookingHoldGuestDetails` clears `guest_details` and `guest_ip_digest` on `expired` and `confirmed` holds older than 30 days while keeping `held` holds and recent holds intact.
