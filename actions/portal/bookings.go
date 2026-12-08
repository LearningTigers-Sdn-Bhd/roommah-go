package portal

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrCompanySuspended = errors.New("Your company cannot change bookings at this property right now. Contact the property.")

type BookingRow struct {
	ID                int64             `json:"id"`
	Code              string            `json:"code"`
	Reference         string            `json:"reference"`
	ExternalReference *string           `json:"external_reference"`
	GuestName         string            `json:"guest_name"`
	Arrival           date.Date         `json:"arrival"`
	Departure         date.Date         `json:"departure"`
	Status            models.StayStatus `json:"-"`
	StatusLabel       string            `json:"status"`
}

func BookingRows(ctx context.Context, userID, propertyID int64, arrivals bool, offset, limit int) ([]BookingRow, error) {
	condition, order := "", "g.id desc"
	if arrivals {
		condition, order = "and s.status = 'confirmed' and s.arrival_date between p.business_date and p.business_date + 6", "s.arrival_date, g.id"
	}
	rows, err := db.Select[BookingRow](ctx, `
		select g.id, p.code, g.reference, g.external_reference, b.name as guest_name,
			s.arrival_date as arrival, s.departure_date as departure, s.status
		from company_users l
		join properties p on p.id = l.property_id and p.status = 'live'
		join stay_groups g on g.property_id = l.property_id and g.company_id = l.company_id
		join guests b on b.property_id = g.property_id and b.id = g.booker_id
		join lateral (select s.arrival_date, s.departure_date, s.status from stays s
			where s.property_id = g.property_id and s.stay_group_id = g.id `+condition+`
			order by s.arrival_date, s.id limit 1) s on true
		where l.user_id = ? and l.status = 'active' and (?::bigint = 0 or l.property_id = ?)
		order by `+order+` limit ? offset ?`, userID, propertyID, propertyID, limit, offset)
	for i := range rows {
		rows[i].StatusLabel = rows[i].Status.Label()
	}
	return rows, err
}

func FindBooking(ctx context.Context, propertyID, companyID, groupID int64) (models.StayGroup, error) {
	return model.Query[models.StayGroup]().WhereEq("property_id", propertyID).
		WhereEq("company_id", companyID).WhereEq("id", groupID).First(ctx)
}

func BookingPath(code string, groupID int64) string {
	return fmt.Sprintf("/portal/%s/bookings/%d", code, groupID)
}

func lockActiveCompany(ctx context.Context, propertyID, companyID, userID int64) (models.Company, error) {
	company, err := db.SelectOne[models.Company](ctx, `select c.* from companies c join company_users l
		on l.property_id = c.property_id and l.company_id = c.id
		where c.property_id = ? and c.id = ? and l.user_id = ? and l.status = 'active' for update of c`,
		propertyID, companyID, userID)
	if err == nil && company.Status == models.CompanySuspended {
		return company, ErrCompanySuspended
	}
	return company, err
}

func lockBooking(ctx context.Context, propertyID, companyID, groupID int64) (models.StayGroup, error) {
	return db.SelectOne[models.StayGroup](ctx, `select * from stay_groups
		where property_id = ? and company_id = ? and id = ? for update`, propertyID, companyID, groupID)
}
