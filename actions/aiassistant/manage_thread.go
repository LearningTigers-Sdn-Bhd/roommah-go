package aiassistant

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

func ResolveThread(ctx context.Context, prop *models.Property, actor *models.User, id string) (bool, error) {
	return updateInboxThread(ctx, prop, actor, id, models.AIThreadOpen, "ai-assistant.thread-resolved")
}

func CloseThread(ctx context.Context, prop *models.Property, actor *models.User, id string) (bool, error) {
	return updateInboxThread(ctx, prop, actor, id, models.AIThreadClosed, "ai-assistant.thread-closed")
}

func updateInboxThread(ctx context.Context, prop *models.Property, actor *models.User, id string, next models.AIThreadStatus, activity string) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		thread, err := inboxQuery(prop.ID).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil || !thread.Status.CanTransitionTo(next) {
			return false, err
		}
		if thread.Status == models.AIThreadEscalated {
			thread.ResolvedAt, thread.ResolvedByUserID = new(date.Now(ctx)), &actor.ID
		}
		_, err = db.Exec(ctx, "update ai_threads set status = ?, resolved_at = ?, resolved_by_user_id = ? where property_id = ? and id = ?",
			next, thread.ResolvedAt, thread.ResolvedByUserID, prop.ID, thread.ID)
		if err != nil {
			return false, err
		}
		err = core.LogActivity(ctx, &prop.ID, actor, activity, "property", prop.ID, map[string]any{"ai_thread_id": thread.ID})
		return err == nil, err
	})
}
