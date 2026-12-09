package transport

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func checkSailingTimes(ctx context.Context, propertyID int64, departureID *int64, leaves, arrives *string) error {
	if departureID != nil && (leaves == nil || arrives == nil) {
		departure, err := db.SelectOne[models.TransportDeparture](ctx, "select * from transport_departures where property_id = ? and id = ?", propertyID, *departureID)
		if err != nil {
			return err
		}
		if leaves == nil {
			leaves = &departure.LeavesAt
		}
		if arrives == nil {
			arrives = &departure.ArrivesAt
		}
	}
	if leaves == nil || arrives == nil || *arrives <= *leaves {
		return refuse("times", "arrives_at", "Arrives must be after Leaves.")
	}
	return nil
}
