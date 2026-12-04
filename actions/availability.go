package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

func FreeUnits(ctx context.Context, propertyID, unitTypeID int64, arrival, departure date.Date) ([]models.Unit, error) {
	if !departure.After(arrival) {
		return []models.Unit{}, nil
	}

	units, err := db.Select[models.Unit](ctx, `
		select u.*
		from units u
		where u.property_id = ?
			and u.unit_type_id = ?
			and u.status = 'available'
			and not exists (
				select 1
				from stay_nights sn
				join stays s on s.id = sn.stay_id
				where sn.unit_id = u.id
					and sn.date >= ?
					and sn.date < ?
					and s.status in ('confirmed', 'checked_in', 'checked_out')
			)
		order by u.name asc, u.id asc
	`, propertyID, unitTypeID, arrival, departure)
	if err != nil {
		return nil, fmt.Errorf("query free units: %w", err)
	}

	return units, nil
}

func IsUnitFree(ctx context.Context, propertyID, unitID int64, arrival, departure date.Date) (bool, error) {
	if !departure.After(arrival) {
		return false, nil
	}

	booked, err := db.SelectOne[int64](ctx, `
		select count(*)
		from stay_nights sn
		join stays s on s.id = sn.stay_id
		where s.property_id = ?
			and sn.unit_id = ?
			and sn.date >= ?
			and sn.date < ?
			and s.status in ('confirmed', 'checked_in', 'checked_out')
	`, propertyID, unitID, arrival, departure)
	if err != nil {
		return false, fmt.Errorf("check unit availability: %w", err)
	}

	return booked == 0, nil
}
