package stays

import (
	"errors"
	"fmt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"net/http"

	"app/actions/core"
	"app/actions/inventory"
	"app/guards"
	"go.laravel.com/web"

	"app/models"
)

type dayUseAction struct {
	Label  string            `json:"label"`
	URL    string            `json:"url"`
	Status models.StayStatus `json:"status,omitempty"`
}

func dayUseActions(prop *models.Property, stay models.Stay) []dayUseAction {
	if !stay.IsDayUse() {
		return nil
	}
	url := fmt.Sprintf("/p/%s/stays/%d", prop.Code, stay.ID)
	actions := []dayUseAction{}
	if stay.Status == models.StayConfirmed {
		if stay.ArrivalDate == prop.BusinessDate {
			actions = append(actions, dayUseAction{"Check in", url + "/status", models.StayCheckedIn})
		}
		actions = append(actions, dayUseAction{"Cancel booking", url + "/cancel", ""})
		if !prop.BusinessDate.Before(stay.ArrivalDate) {
			actions = append(actions, dayUseAction{"Mark no-show", url + "/no-show", ""})
		}
	}
	if stay.Status == models.StayCheckedIn {
		actions = append(actions, dayUseAction{"Check out", url + "/status", models.StayCheckedOut})
	}
	if stay.Status.CanTransitionTo(models.StayConfirmed) && !stay.ArrivalDate.Before(prop.BusinessDate) {
		actions = append(actions, dayUseAction{"Reinstate", url + "/status", models.StayConfirmed})
	}
	if (stay.Status == models.StayConfirmed || stay.Status == models.StayCheckedIn) && !stay.ArrivalDate.Before(prop.BusinessDate) {
		actions = append(actions, dayUseAction{"Move unit", url + "/unit-assignment", ""})
	}
	return actions
}

// Form identifiers may refer only to resources of the current property.
func validateDayUseResources(r *web.Request, propertyID int64, form StoreStay) *web.Response {
	resources := []struct {
		table string
		id    *int64
	}{
		{"unit_types", &form.UnitTypeID}, {"rate_plans", &form.RatePlanID}, {"units", form.UnitID},
		{"guests", form.GuestID}, {"booking_sources", form.BookingSourceID}, {"market_segments", form.MarketSegmentID},
		{"payment_methods", form.PaymentMethodID}, {"companies", form.CompanyID},
	}
	if form.SalesPersonID != nil {
		ok, err := db.SelectOne[bool](r, "select exists(select 1 from property_memberships where property_id = ? and user_id = ?)", propertyID, *form.SalesPersonID)
		if err != nil {
			return web.Fail(err)
		}
		if !ok {
			return web.Abort(http.StatusNotFound)
		}
	}
	for _, resource := range resources {
		if resource.id == nil {
			continue
		}
		exists, err := db.SelectOne[bool](r, "select exists(select 1 from "+resource.table+" where property_id = ? and id = ?)", propertyID, *resource.id)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.Abort(http.StatusNotFound)
		}
	}
	return nil
}

func dayUseConversionProps(r *web.Request, prop *models.Property, stay models.Stay) (map[string]any, error) {
	if stay.IsDayUse() || stay.UnitID == nil || stay.CheckedInAt == nil || stay.Status != models.StayCheckedIn ||
		stay.ArrivalDate != prop.BusinessDate || core.PropertyToday(r, prop.ID) != prop.BusinessDate ||
		!guards.HasPermission(r, models.PermReservationsManage) {
		return nil, nil
	}
	if err := inventory.CheckDayUseUnitType(r, prop.ID, stay.UnitTypeID); err != nil {
		if errors.Is(err, inventory.ErrDayUseBedType) {
			return nil, nil
		}
		return nil, err
	}
	now := date.Now(r).In(core.PropertyLocation(r, prop.ID))
	plans, err := db.Select[models.RatePlan](r, `
  select rp.* from rate_plans rp join rate_plan_unit_types link on link.rate_plan_id = rp.id
  where rp.property_id = ? and link.unit_type_id = ? and rp.pricing_basis = 'day_use'
    and rp.active and rp.archived_at is null order by rp.position, rp.id
 `, prop.ID, stay.UnitTypeID)
	if err != nil {
		return nil, err
	}
	choices := make([]models.EnumOption, 0, len(plans))
	for _, plan := range plans {
		choices = append(choices, models.EnumOption{Value: fmt.Sprint(plan.ID), Label: plan.Name})
	}
	return map[string]any{
		"url":   fmt.Sprintf("/p/%s/stays/%d/day-use-checkout", prop.Code, stay.ID),
		"start": stay.CheckedInAt.In(now.Location()).Format("15:04"), "end": now.Format("15:04"),
		"plans": choices, "canCollect": guards.HasPermission(r, models.PermPaymentRecord),
	}, nil
}
