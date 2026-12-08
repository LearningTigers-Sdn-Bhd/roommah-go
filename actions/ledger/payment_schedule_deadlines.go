package ledger

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var ErrBookingCompany = errors.New("Select an active company from this property.")

func bookingCompany(ctx context.Context, propertyID int64, companyID *int64) (models.Company, error) {
	if companyID == nil {
		return models.Company{}, nil
	}
	company, err := model.Query[models.Company]().WhereEq("id", *companyID).WhereEq("property_id", propertyID).WhereEq("status", models.CompanyActive).First(ctx)
	if db.IsNotFound(err) {
		return company, ErrBookingCompany
	}
	return company, err
}

func setReservationPaymentSchedule(ctx context.Context, prop *models.Property, group *models.StayGroup) error {
	if group.DepositDueAt != nil || group.CompanyID == nil {
		return nil
	}
	company, err := bookingCompany(ctx, prop.ID, group.CompanyID)
	if err != nil || !company.HasPaymentSchedule() {
		return err
	}
	channel, err := groupHasChannelBooking(ctx, prop.ID, group.ID)
	if err != nil || channel {
		return err
	}
	arrival, err := db.SelectOne[*date.Date](ctx, "select min(arrival_date) from stays where property_id = ? and stay_group_id = ? and status in ('confirmed', 'checked_in', 'checked_out')",
		prop.ID, group.ID)
	if err != nil || arrival == nil {
		return err
	}
	settings, err := core.AgentPropertySettings(ctx, prop.ID)
	if err != nil {
		return err
	}
	terms := core.EffectiveAgentPaymentTerms(settings, company)
	if err := applyScheduleDeadlines(group, settings, terms, date.Now(ctx), *arrival); err != nil {
		return err
	}
	return model.Save(ctx, group)
}

func applyScheduleDeadlines(group *models.StayGroup, settings models.PropertySetting, terms core.AgentPaymentTerms, booked time.Time, arrival date.Date) error {
	zone, err := time.LoadLocation(settings.TimeZone)
	if err != nil {
		return err
	}
	checkIn, err := time.ParseInLocation("2006-01-02 15:04", arrival.String()+" "+settings.CheckInTime, zone)
	if err != nil {
		return err
	}
	deposit := booked.Add(time.Duration(terms.Hours) * time.Hour)
	if deposit.After(checkIn) {
		deposit = checkIn
	}
	if minimum := booked.Add(30 * time.Minute); deposit.Before(minimum) {
		deposit = minimum
	}
	fullDay := arrival.AddDays(-terms.Days)
	percent := terms.Percent
	if percent >= 100 || !fullDay.After(date.Of(deposit.In(zone))) {
		percent = 100
	} else {
		full := fullDay.AddDays(1).In(zone).Add(-time.Microsecond).UTC()
		group.FullPaymentDueAt = &full
	}
	group.DepositDueAt, group.DepositPercent = new(deposit.UTC()), &percent
	return nil
}
