package guestrequests

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

type QueueRow struct {
	ID             int64                     `json:"id"`
	Type           models.GuestRequestType   `json:"type"`
	Source         models.GuestRequestSource `json:"source"`
	Details        string                    `json:"details"`
	Status         models.GuestRequestStatus `json:"status"`
	StatusLabel    string                    `json:"statusLabel"`
	AssignedTo     *int64                    `json:"assignedTo"`
	Assignee       *string                   `json:"assignee"`
	Unit           *string                   `json:"unit"`
	Reservation    *string                   `json:"reservation"`
	Opened         string                    `json:"opened"`
	Resolved       *string                   `json:"resolved"`
	ResolutionNote *string                   `json:"resolutionNote"`
}

func Queue(ctx context.Context, p *models.Property, status string, requestID int64, offset int) ([]QueueRow, error) {
	rows, err := db.Select[QueueRow](ctx, `
		select r.id,r.type,r.source,r.details,r.status,r.assigned_to,r.resolution_note,
			r.opened_business_date::text as opened,r.resolved_business_date::text as resolved,
			u.name as unit, s.reference as reservation, a.name as assignee
		from guest_requests r left join units u on u.id=r.unit_id and u.property_id=r.property_id
		left join stays s on s.id=r.stay_id and s.property_id=r.property_id
		left join users a on a.id=r.assigned_to
		where r.property_id=? and (case when ?::bigint>0 then r.id=?
			when ?='active' then r.status in ('open','in_progress') else ?='all' or r.status=? end)
		order by r.opened_at desc,r.id desc limit 51 offset ?
	`, p.ID, requestID, requestID, status, status, status, offset)
	for i := range rows {
		rows[i].StatusLabel = rows[i].Status.Label()
	}
	return rows, err
}
