package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type StayAddOnView struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Quantity    int             `json:"quantity"`
	UnitAmount  numeric.Decimal `json:"unit_amount"`
	ServiceDate *date.Date      `json:"service_date"`
	Posted      bool            `json:"posted"`
}

func StayAddOns(ctx context.Context, propertyID, stayID int64) ([]StayAddOnView, error) {
	return db.Select[StayAddOnView](ctx, `
		select a.id, c.name || coalesce(' · ' || g.label, '') || case when l.id is null then ''
			else ' · ' || (case l.mode when 'road' then 'Transfer' else 'Boat' end) || ' ' || l.direction end as name, a.quantity, a.unit_amount, a.service_date,
			(a.folio_line_id is not null) as posted
		from stay_add_ons a join stays s on s.id = a.stay_id
		join charge_items c on c.id = a.charge_item_id and c.property_id = s.property_id
		left join property_age_groups g on g.id = a.age_group_id and g.property_id = s.property_id
		left join stay_transport_leg_add_ons x on x.stay_add_on_id = a.id
		left join stay_transport_legs l on l.id = x.leg_id and l.property_id = s.property_id
		where s.property_id = ? and s.id = ? order by a.service_date nulls first, a.id
	`, propertyID, stayID)
}
