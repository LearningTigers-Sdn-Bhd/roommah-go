package stays

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type CreateQuery struct {
	UnitID    int64  `json:"unit_id"`
	Arrival   string `json:"arrival"`
	Departure string `json:"departure"`
}

func Create(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[CreateQuery]()
	props, units, err := createStayOptions(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	arrival, departure := createStayDates(q, prop.BusinessDate)
	prefillUnitID, prefillUnitTypeID := bookingPrefillUnit(q.UnitID, units)
	props["guestMatchesUrl"] = guestMatchesURL(r, prop.Code)
	props["canOverrideCredit"] = guards.HasPermission(r, models.PermCompanyCreditOverride)
	props["stayTypes"] = models.StayTypeOptions()
	props["walkInStatuses"] = []models.EnumOption{
		{Value: string(models.StayCheckedIn), Label: "Still in house"},
	}
	if guards.HasPermission(r, models.PermPaymentRecord) {
		props["walkInStatuses"] = append(props["walkInStatuses"].([]models.EnumOption), models.EnumOption{Value: string(models.StayCheckedOut), Label: "Already checked out"})
		methods, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", prop.ID).WhereEq("active", true).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		payOptions := []models.EnumOption{}
		for _, method := range methods {
			if method.Type.AddableByStaff() {
				payOptions = append(payOptions, models.EnumOption{Value: fmt.Sprint(method.ID), Label: method.Name})
			}
		}
		props["walkInPaymentMethods"] = payOptions
	}
	props["businessDate"] = prop.BusinessDate.String()
	props["canOverrideRates"] = guards.HasPermission(r, models.PermRatesOverride)
	props["dayUseUrl"] = "/p/" + prop.Code + "/stays/day-use-offers"
	props["stayKinds"] = models.StayKindOptions()
	props["defaults"] = map[string]any{
		"arrivalDate":   arrival.String(),
		"departureDate": departure.String(),
		"adults":        2,
		"unitId":        prefillUnitID,
		"unitTypeId":    prefillUnitTypeID,
	}
	props["storeUrl"] = "/p/" + prop.Code + "/stays"
	props["indexUrl"] = "/p/" + prop.Code + "/stays"
	return inertia.Render("Stays/Create", props)
}

func createStayOptions(r *web.Request, propertyID int64) (inertia.Props, []models.Unit, error) {
	unitTypes, err := model.Query[models.UnitType]().WhereEq("property_id", propertyID).WhereNull("archived_at").OrderBy("id").Get(r)
	if err != nil {
		return nil, nil, err
	}
	units, err := model.Query[models.Unit]().WhereEq("property_id", propertyID).WhereEq("status", models.UnitAvailable).OrderBy("name").Get(r)
	if err != nil {
		return nil, nil, err
	}
	ratePlans, err := inventory.StaffRatePlanOptions(r, propertyID, false)
	if err != nil {
		return nil, nil, err
	}
	activities, err := db.Select[models.RatePlanActivity](r, `
		select a.* from rate_plan_activities a
		join rate_plans rp on rp.id = a.rate_plan_id and rp.property_id = a.property_id
		join charge_items c on c.id = a.charge_item_id and c.property_id = a.property_id
		where a.property_id = ? and a.active and rp.active and rp.archived_at is null and rp.fixed_nights > 0 and c.active
		order by a.position, a.id
	`, propertyID)
	if err != nil {
		return nil, nil, err
	}
	owners, err := stayOwnerOptions(r, propertyID)
	if err != nil {
		return nil, nil, err
	}
	segments, err := ledger.AvailableMarketSegments(r, propertyID)
	if err != nil {
		return nil, nil, err
	}
	salesPeople, err := ledger.AvailableSalesPeople(r, propertyID)
	if err != nil {
		return nil, nil, err
	}
	extras, err := ledger.StayAddOnOptions(r, propertyID)
	if err != nil {
		return nil, nil, err
	}
	companies, err := ledger.BookingCompanyOptions(r, propertyID)
	if err != nil {
		return nil, nil, err
	}
	return inertia.Props{
		"addOnOptions": extras, "companies": companies, "marketSegments": segments, "salesPeople": salesPeople,
		"activityOptions": activities, "eligibleOwners": owners, "unitTypes": unitTypes, "units": units, "ratePlans": ratePlans,
	}, units, nil
}

func createStayDates(q CreateQuery, businessDate date.Date) (date.Date, date.Date) {
	arrival := businessDate
	if parsed, err := date.Parse(q.Arrival); q.Arrival != "" && err == nil && !parsed.Before(businessDate) {
		arrival = parsed
	}
	departure := arrival.AddDays(2)
	if parsed, err := date.Parse(q.Departure); q.Departure != "" && err == nil && parsed.After(arrival) {
		departure = parsed
	}
	return arrival, departure
}

func bookingPrefillUnit(unitID int64, units []models.Unit) (*int64, *int64) {
	for _, u := range units {
		if u.ID == unitID {
			return new(u.ID), new(u.UnitTypeID)
		}
	}
	return nil, nil
}
