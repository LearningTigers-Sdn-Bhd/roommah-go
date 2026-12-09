package aiassistant

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const InboxPageSize = 25

type InboxFilters struct {
	All    bool
	Place  models.AIPlace
	From   *time.Time
	Until  *time.Time
	Offset int
}

type InboxRow struct {
	ID            string                `json:"id"`
	Place         models.AIPlace        `json:"-"`
	Status        models.AIThreadStatus `json:"-"`
	PlaceLabel    string                `json:"place"`
	Badge         models.Badge          `json:"status"`
	LastMessageAt time.Time             `json:"lastMessageAt"`
	EscalatedAt   *time.Time            `json:"escalatedAt"`
	Guest         *string               `json:"guest"`
	Unit          *string               `json:"unit"`
	Summary       *string               `json:"summary"`
}

func inboxQuery(propertyID int64) *model.Builder[models.AIThread] {
	return threadQuery(propertyID).WhereNe("place", models.AIPlaceStaff)
}

func InboxCount(ctx context.Context, propertyID int64) (int, error) {
	return inboxQuery(propertyID).WhereEq("status", models.AIThreadEscalated).Count(ctx)
}

func InboxRows(ctx context.Context, propertyID int64, f InboxFilters) ([]InboxRow, error) {
	rows, err := db.Select[InboxRow](ctx, `
		with page as (
			select id, property_id, stay_id, ai_contact_id, place, status, last_message_at, escalated_at, handover_summary
			from ai_threads where property_id = ? and place <> 'staff'
				and (? or status = 'escalated') and (? = '' or place = ?)
				and (?::timestamptz is null or last_message_at >= ?)
				and (?::timestamptz is null or last_message_at < ?)
			order by case when ? then last_message_at end desc,
				case when not ? then escalated_at end, id
			limit ? offset ?
		)
		select t.id, t.place, t.status, t.last_message_at, t.escalated_at, coalesce(g.name, linked.name, c.name) as guest, u.name as unit,
			left(coalesce(t.handover_summary, m.content), 160) as summary
		from page t
		left join stays s on s.property_id = t.property_id and s.id = t.stay_id
		left join guests g on g.property_id = t.property_id and g.id = s.guest_id
		left join ai_contacts c on c.property_id = t.property_id and c.id = t.ai_contact_id
		left join guests linked on linked.property_id = c.property_id and linked.id = c.guest_id
		left join units u on u.property_id = t.property_id and u.id = s.unit_id
		left join lateral (
			select content from ai_messages where property_id = t.property_id and ai_thread_id = t.id and role = 'user'
			order by id desc limit 1
		) m on t.handover_summary is null
		order by case when ? then t.last_message_at end desc,
			case when not ? then t.escalated_at end, t.id
	`, propertyID, f.All, f.Place, f.Place, f.From, f.From, f.Until, f.Until, f.All, f.All, InboxPageSize+1, f.Offset, f.All, f.All)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Badge = rows[i].Status.Badge()
		rows[i].PlaceLabel = rows[i].Place.Label()
	}
	return rows, nil
}

type InboxConversation struct {
	ID       string             `json:"id"`
	Status   models.Badge       `json:"status"`
	Place    string             `json:"place"`
	StayID   *int64             `json:"stayId"`
	Summary  *string            `json:"summary"`
	Messages []models.AIMessage `json:"messages"`
}

func InboxThread(ctx context.Context, propertyID int64, id string) (InboxConversation, error) {
	thread, err := inboxQuery(propertyID).WhereEq("id", id).First(ctx)
	if err != nil {
		return InboxConversation{}, err
	}
	messages, err := model.Query[models.AIMessage]().WhereEq("property_id", propertyID).
		WhereEq("ai_thread_id", id).WhereNe("role", models.AIMessageProvider).OrderBy("id").Get(ctx)
	return InboxConversation{
		ID: thread.ID, Status: thread.Status.Badge(), Place: thread.Place.Label(),
		StayID: thread.StayID, Summary: thread.HandoverSummary, Messages: messages,
	}, err
}
