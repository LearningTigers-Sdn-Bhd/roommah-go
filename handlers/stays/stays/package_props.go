package stays

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
	"app/models"
	"app/services"
)

func attachStayPackageTags(r *web.Request, propertyID int64, rows []staySummary) error {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	tags, err := ledger.PackageStayTagsForStays(r, propertyID, models.CurrentUser(r), ids)
	if err != nil {
		return err
	}
	for i := range rows {
		if tag, ok := tags[rows[i].ID]; ok {
			rows[i].PackageTag = new(tag)
		}
	}
	return nil
}

func attachStayPackageProps(r *web.Request, prop *models.Property, stay models.Stay, props inertia.Props) error {
	card, err := ledger.BuildStayPackageCard(r, prop, models.CurrentUser(r), stay.ID)
	if err != nil {
		return err
	}
	if card != nil {
		props["packageCard"] = card
	}
	activities, err := ledger.StayPackageActivities(r, prop.ID, stay.ID)
	if err != nil {
		return err
	}
	props["packageActivities"] = activities
	if guards.HasPermission(r, models.PermReservationsManage) && stay.BedID == nil && !stay.IsDayUse() &&
		(stay.Status == models.StayConfirmed || stay.Status == models.StayCheckedIn) &&
		(card != nil || (stay.RatePlan != nil && stay.RatePlan.IsPackage())) {
		ages, err := ledger.StayChildAges(r, prop.ID, stay.ID)
		if err != nil {
			return err
		}
		props["packageParty"] = map[string]any{
			"url":    fmt.Sprintf("/p/%s/stays/%d/party", prop.Code, stay.ID),
			"adults": stay.Adults, "childAges": append([]int{}, ages...),
		}
	}
	return nil
}

func attachManageStayProps(r *web.Request, prop *models.Property, stayID int64, props inertia.Props) error {
	options, err := ledger.StayAddOnOptions(r, prop.ID)
	if err != nil {
		return err
	}
	props["addOnOptions"] = options
	props["addOnUrl"] = fmt.Sprintf("/p/%s/stays/%d/add-ons", prop.Code, stayID)
	segments, err := ledger.AvailableMarketSegments(r, prop.ID)
	if err != nil {
		return err
	}
	props["marketSegments"] = segments
	props["marketSegmentUrl"] = fmt.Sprintf("/p/%s/stays/%d/market-segment", prop.Code, stayID)
	salesPeople, err := ledger.AvailableSalesPeople(r, prop.ID)
	if err != nil {
		return err
	}
	props["salesPeople"] = salesPeople
	props["salesPersonUrl"] = fmt.Sprintf("/p/%s/stays/%d/sales-person", prop.Code, stayID)
	return nil
}

func loadStayPasscodeProps(r *web.Request, code string, propertyID, stayID int64) map[string]any {
	rows, _ := model.Query[models.DoorPasscode]().
		WhereEq("property_id", propertyID).WhereEq("stay_id", stayID).
		With("door_lock").OrderByDesc("id").Get(r)
	items := make([]map[string]any, len(rows))
	for i, p := range rows {
		lockName := ""
		if p.DoorLock != nil {
			lockName = p.DoorLock.Name
		}
		items[i] = map[string]any{
			"id":        p.ID,
			"lockName":  lockName,
			"status":    p.Status.Badge(),
			"startsAt":  p.StartsAt,
			"endsAt":    p.EndsAt,
			"error":     p.Error,
			"hasCode":   p.CodeEncrypted != nil,
			"revealUrl": fmt.Sprintf("/p/%s/stays/%d/passcodes/%d/reveal", code, stayID, p.ID),
			"retryUrl":  fmt.Sprintf("/p/%s/settings/door-locks/passcodes/%d/retry", code, p.ID),
		}
	}
	return map[string]any{
		"items":            items,
		"canManage":        guards.HasPermission(r, models.PermLocksManage),
		"ttlockConfigured": services.From(r).TTLockConfigured(),
		"syncUrl":          fmt.Sprintf("/p/%s/stays/%d/passcodes/sync", code, stayID),
	}
}

func mapPackageCreateStayError(err error) *web.Response {
	switch {
	case errors.Is(err, inventory.ErrStayLengthMismatch):
		return web.Invalid("arrival_date", err.Error())
	case errors.Is(err, inventory.ErrPackageCompanyRate), errors.Is(err, inventory.ErrPackagePriceMissing), errors.Is(err, inventory.ErrPackageBelowInclusions),
		errors.Is(err, inventory.ErrRateBelowInclusions):
		return web.Invalid("rate_plan_id", err.Error())
	case errors.Is(err, ledger.ErrActivityNotInPackage), errors.Is(err, ledger.ErrActivityDateInvalid):
		return web.Invalid("package_activities", err.Error())
	default:
		return nil
	}
}

func authorizeStayPriceOverride(r *web.Request, propertyID int64, form *StoreStay) *web.Response {
	if form.OverrideTotal != nil {
		plan, err := ledger.FindActiveRatePlan(r, propertyID, form.UnitTypeID, form.RatePlanID)
		if err != nil {
			return mapCreateStayError(err)
		}
		if plan.IsPackage() && !guards.HasPermission(r, models.PermRatesOverride) {
			return web.Abort(http.StatusForbidden)
		}
		if !plan.IsPackage() && form.StayType != models.StayDayUse {
			form.OverrideTotal, form.OverrideReason = nil, nil
		}
	}
	return nil
}
