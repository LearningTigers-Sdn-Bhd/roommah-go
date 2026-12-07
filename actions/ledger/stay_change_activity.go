package ledger

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

func stayRemovalDetails(ctx context.Context, stay models.Stay, details map[string]any, reasons []string) (map[string]any, error) {
	total, err := db.SelectOne[numeric.Decimal](ctx, `select coalesce(sum(n.amount), 0) from stay_nights n
		join stays s on s.id = n.stay_id where s.property_id = ? and s.id = ?`, stay.PropertyID, stay.ID)
	if err != nil {
		return nil, err
	}
	details["booked_total"], details["arrival"], details["departure"] = total.Round(2).String(), stay.ArrivalDate.String(), stay.DepartureDate.String()
	if len(reasons) != 0 {
		details["reason"] = strings.TrimSpace(reasons[0])
	}
	return details, nil
}
