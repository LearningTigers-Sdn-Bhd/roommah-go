package aiassistant

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"

	"app/actions/core"
	"app/events"
	"app/models"
	"app/notifications"
)

func handOverTx(ctx context.Context, prop *models.Property, thread *models.AIThread, summary string) (string, error) {
	summary = trimRunes(strings.TrimSpace(summary), 500)
	if thread.Place == models.AIPlaceStaff {
		return "Please ask your property administrator for help with this question.", nil
	}
	if thread.Status == models.AIThreadEscalated {
		return "The team has this question too.", appendHandover(ctx, thread, summary)
	}
	if !thread.Status.CanTransitionTo(models.AIThreadEscalated) {
		return "", ErrThreadClosed
	}
	if summary == "" {
		summary = "The guest asked for help."
	}
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `
		update ai_threads set status = ?, escalated_at = ?, handover_summary = ?, resolved_at = null, resolved_by_user_id = null
		where property_id = ? and id = ?
	`, models.AIThreadEscalated, now, summary, prop.ID, thread.ID)
	if err != nil {
		return "", err
	}
	thread.Status, thread.EscalatedAt, thread.HandoverSummary = models.AIThreadEscalated, &now, &summary
	e := events.AIEscalated{
		PropertyID: prop.ID, ThreadID: thread.ID, Place: string(thread.Place),
		ReservationID: thread.StayID, Summary: summary, EscalatedAt: now,
	}
	if err := notifyHandover(ctx, prop, thread, summary); err != nil {
		return "", err
	}
	return "", db.AfterCommit(ctx, func(ctx context.Context) error {
		return event.Dispatch(ctx, e)
	})
}

func appendHandover(ctx context.Context, thread *models.AIThread, summary string) error {
	current := ""
	if thread.HandoverSummary != nil {
		current = *thread.HandoverSummary
	}
	if summary == "" || strings.Contains(current, summary) {
		return nil
	}
	text := trimRunes(strings.TrimSpace(current+"\n"+summary), 1000)
	_, err := db.Exec(ctx, "update ai_threads set handover_summary = ? where property_id = ? and id = ?", text, thread.PropertyID, thread.ID)
	if err == nil {
		thread.HandoverSummary = &text
	}
	return err
}

func notifyHandover(ctx context.Context, prop *models.Property, thread *models.AIThread, summary string) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermReservationsView, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name, Title: "Chat handed over", Body: thread.Place.Label() + ": " + summary,
		ActionLabel: "Open chat", ActionURL: "/p/" + prop.Code + "/ai-chats?thread=" + thread.ID,
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, thread.StayID, models.NotifAIThreadEscalated, recipients, payload,
		notifications.AIThreadEscalated{StaffEventPayload: payload})
}

func trimRunes(text string, limit int) string {
	count := 0
	for index := range text {
		if count == limit {
			return text[:index]
		}
		count++
	}
	return text
}
