package group

import (
	"context"

	"go.laravel.com/date"

	"app/actions/operations"
)

type Timeline struct {
	Property PropertyAccess              `json:"property"`
	Data     operations.StayCalendarData `json:"data"`
}

func TimelineRows(ctx context.Context, properties []PropertyAccess, start date.Date, days int) ([]Timeline, error) {
	out := make([]Timeline, 0, len(properties))
	for _, access := range properties {
		p := access.Property()
		data, err := operations.BuildStayCalendar(ctx, &p, start, days)
		if err != nil {
			return nil, err
		}
		data.RatePlans = nil
		for i := range data.Stays {
			stay := &data.Stays[i]
			stay.CanEdit, stay.CanDragStart = false, false
			if !access.Guests {
				stay.GuestName = ""
			}
		}
		for i := range data.Blocks {
			data.Blocks[i].Notes = ""
		}
		out = append(out, Timeline{Property: access, Data: data})
	}
	return out, nil
}
