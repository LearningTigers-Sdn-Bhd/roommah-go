package ledger

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func stayTransportAddOnLabel(ctx context.Context, propertyID, addOnID int64) (string, error) {
	type legLabel struct {
		Mode      models.TransportMode
		Direction models.TransportDirection
	}
	leg, err := db.SelectOne[legLabel](ctx, `select l.mode, l.direction
		from stay_transport_leg_add_ons x join stay_transport_legs l on l.id = x.leg_id
		where l.property_id = ? and x.stay_add_on_id = ?`, propertyID, addOnID)
	if db.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return leg.Direction.Label(leg.Mode), nil
}
