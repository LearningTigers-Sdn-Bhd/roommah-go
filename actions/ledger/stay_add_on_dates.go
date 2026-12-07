package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

func SyncStayAddOnDatesTx(ctx context.Context, prop *models.Property, previous models.Stay, arrival, departure date.Date) error {
	if previous.ArrivalDate == arrival && previous.DepartureDate == departure {
		return nil
	}
	today := core.PropertyToday(ctx, prop.ID)
	start := core.MaxDate(today, arrival)
	_, err := db.Exec(ctx, `
		with nights as (
			select d::date as day from generate_series(?::date, ?::date - 1, '1 day') d
			where d::date < ? or d::date >= ?
		), template_dates as (
			select min(service_date) as first_date, max(service_date) as last_date
			from stay_add_ons where stay_id = ? and nightly
		)
		insert into stay_add_ons(stay_id, charge_item_id, age_group_id, quantity, unit_amount, service_date, nightly)
		select a.stay_id, a.charge_item_id, a.age_group_id, a.quantity, a.unit_amount, n.day, true
		from nights n cross join template_dates t
		join stay_add_ons a on a.stay_id = ? and a.nightly
		join stays s on s.id = a.stay_id and s.property_id = ?
		where a.service_date = case when n.day < ? then t.first_date else t.last_date end
	`, start, departure, previous.ArrivalDate, previous.DepartureDate, previous.ID, previous.ID, prop.ID, previous.ArrivalDate)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		delete from stay_add_ons a using stays s
		where a.stay_id = s.id and s.property_id = ? and s.id = ? and a.folio_line_id is null
			and a.service_date >= ? and (a.service_date < ? or a.service_date > ? or (a.nightly and a.service_date = ?))
	`, prop.ID, previous.ID, today, arrival, departure, departure)
	return err
}
