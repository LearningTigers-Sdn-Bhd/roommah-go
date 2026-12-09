package aiassistant

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/models"
)

type ContactThread struct {
	ID            string                `json:"id"`
	Status        models.AIThreadStatus `json:"-"`
	Badge         models.Badge          `json:"status"`
	LastMessageAt time.Time             `json:"lastMessageAt"`
	Summary       *string               `json:"summary"`
	Turns         int                   `json:"turns"`
}

func ContactThreads(ctx context.Context, propertyID, contactID int64, offset int) ([]ContactThread, error) {
	rows, err := db.Select[ContactThread](ctx, `
		select t.id, t.status, t.last_message_at,
			left(coalesce(t.handover_summary, m.content), 160) as summary,
			(select count(*) from ai_turns v where v.property_id = t.property_id and v.ai_thread_id = t.id) as turns
		from ai_threads t
		left join lateral (
			select content from ai_messages m where m.property_id = t.property_id and m.ai_thread_id = t.id and m.role = 'user'
			order by m.id desc limit 1
		) m on t.handover_summary is null
		where t.property_id = ? and t.ai_contact_id = ?
		order by t.last_message_at desc, t.id limit ? offset ?
	`, propertyID, contactID, InboxPageSize+1, offset)
	for i := range rows {
		rows[i].Badge = rows[i].Status.Badge()
	}
	return rows, err
}

func ContactIDForThread(ctx context.Context, propertyID int64, id string) (*int64, error) {
	thread, err := inboxQuery(propertyID).WhereEq("id", id).First(ctx)
	return thread.AIContactID, err
}
