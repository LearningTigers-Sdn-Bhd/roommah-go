package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions/aiassistant"
	"app/actions/kiosk"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	// Hourly so every time zone closes soon after its local midnight; the action refuses dates that have not ended.
	s.Command("night-audit:run").Hourly()
	s.Command("stays:send-pre-arrival").DailyAt("09:00")
	s.Command("channels:full-sync").DailyAt("03:00")
	s.Command("channels:pull-revisions").EveryFiveMinutes()
	s.Command("booking:expire-holds").EveryMinute().OnOneRunner().WithoutOverlapping()
	s.Command("booking:submit-refunds").EveryMinute().OnOneRunner().WithoutOverlapping()
	s.Command("door-locks:expire").EveryFiveMinutes()
	s.Command("agent-payments:send-reminders").EveryFifteenMinutes().OnOneRunner().WithoutOverlapping()
	s.Command("onboarding:send-reminders").Hourly().OnOneRunner().WithoutOverlapping()
	s.Command("commissions:record").Hourly().OnOneRunner().WithoutOverlapping()
	s.Command("commissions:vouchers").DailyAt("22:00").OnOneRunner().WithoutOverlapping()
	s.Command("einvoices:consolidate").LastDayOfMonth("20:00").OnOneRunner().WithoutOverlapping()
	s.Command("einvoices:recover").EveryFiveMinutes().OnOneRunner().WithoutOverlapping()
	s.Command("accounting:recover").Hourly().OnOneRunner().WithoutOverlapping()
	s.Command("sign-ins:prune").DailyAt("03:40").OnOneRunner().WithoutOverlapping()
	s.Command("support:sweep").EveryMinute().OnOneRunner().WithoutOverlapping()
	s.Command("api-idempotency:prune").DailyAt("03:45").OnOneRunner().WithoutOverlapping()
	s.Command("webhooks:recover").EveryFiveMinutes().OnOneRunner().WithoutOverlapping()
	s.Command("webhooks:prune").DailyAt("03:55").OnOneRunner().WithoutOverlapping()
	s.Call("ai-assistant:close-quiet-threads", aiassistant.CloseQuietThreads).DailyAt("03:25").OnOneRunner().WithoutOverlapping()
	s.Command("guests:purge-expired-scans").DailyAt("03:30").OnOneRunner().WithoutOverlapping()
	s.Call("ai-assistant:purge-messages", aiassistant.PurgeMessageText).DailyAt("03:35").OnOneRunner().WithoutOverlapping()
	s.Command("notifications:prune-mail-logs").DailyAt("03:45").OnOneRunner().WithoutOverlapping()
	s.Command("booking:purge-hold-guest-details").DailyAt("03:50").OnOneRunner().WithoutOverlapping()
	s.Command("notifications:prune").DailyAt("04:00").OnOneRunner().WithoutOverlapping()
	s.Call("kiosk:release-expired-holds", kiosk.ReleaseExpiredWalkInHolds).EveryMinute().OnOneRunner().WithoutOverlapping()
}
