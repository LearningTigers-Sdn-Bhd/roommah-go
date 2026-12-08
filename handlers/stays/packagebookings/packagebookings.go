package packagebookings

import (
	"errors"
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type packageOption struct {
	ID          int64                     `json:"id"`
	Name        string                    `json:"name"`
	FixedNights int                       `json:"fixedNights"`
	Legs        []packageLegOption        `json:"legs"`
	Activities  []models.RatePlanActivity `json:"activities"`
}

type packageLegOption struct {
	LegOrder       int               `json:"legOrder"`
	PropertyID     *int64            `json:"propertyId"`
	PropertyName   string            `json:"propertyName"`
	DefaultNights  int               `json:"defaultNights"`
	ThirdPartyName *string           `json:"thirdPartyName"`
	UnitTypes      []models.UnitType `json:"unitTypes"`
}

func Create(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	actor := models.CurrentUser(r)
	options, err := loadPackageOptions(r, prop, actor)
	if err != nil {
		return web.Fail(err)
	}
	sources, err := model.Query[models.BookingSource]().WhereEq("property_id", prop.ID).WhereEq("is_active", true).WhereNull("deleted_at").OrderBy("sort_order").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	companies, err := ledger.BookingCompanyOptions(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Stays/CreatePackage", inertia.Props{
		"packages":       options,
		"bookingSources": sources,
		"companies":      companies,
		"currency":       prop.Currency,
		"businessDate":   prop.BusinessDate.String(),
		"propertyId":     prop.ID,
		"canOverride":    guards.HasPermission(r, models.PermRatesOverride),
		"quoteUrl":       "/p/" + prop.Code + "/stays/package/quote",
		"storeUrl":       "/p/" + prop.Code + "/stays/package",
		"listUrl":        "/p/" + prop.Code + "/stays",
	})
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Bind[ledger.CreatePackageBookingInput]()
	if err != nil {
		return web.Fail(err)
	}
	if form.GuestID == nil && form.GuestName == "" {
		return web.Invalid("guest_name", "Enter a guest name.")
	}
	form.AllowOverride = guards.HasPermission(r, models.PermRatesOverride)
	res, err := ledger.CreatePackageBooking(r, prop, models.CurrentUser(r), form)
	if err != nil {
		return mapPackageBookingErr(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Package booking %s created.", res.Seller.Reference))
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, res.Seller.ID))
}

func loadPackageOptions(r *web.Request, prop *models.Property, actor *models.User) ([]packageOption, error) {
	plans, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).
		WhereEq("pricing_basis", models.PricingPackage).WhereEq("active", true).WhereNull("archived_at").
		WhereRaw("fixed_nights > 0").OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	activeIDs, err := core.ActiveUserPropertyIDs(r, actor.ID)
	if err != nil {
		return nil, err
	}
	out := []packageOption{}
	for _, plan := range plans {
		legs, err := inventory.RatePlanPackageLegs(r, prop.ID, plan.ID)
		if err != nil {
			return nil, err
		}
		if len(legs) == 0 {
			continue
		}
		legOpts, ok, err := buildLegOptions(r, prop, plan.ID, activeIDs, legs)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		acts, err := inventory.RatePlanActivities(r, prop.ID, plan.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, packageOption{
			ID: plan.ID, Name: plan.Name, FixedNights: *plan.FixedNights, Legs: legOpts, Activities: slices.DeleteFunc(acts, func(a models.RatePlanActivity) bool { return a.ChargeItem == nil || !a.ChargeItem.Active }),
		})
	}
	return out, nil
}

func buildLegOptions(r *web.Request, prop *models.Property, planID int64, activeIDs []int64, legs []models.RatePlanPackageLeg) ([]packageLegOption, bool, error) {
	opts := make([]packageLegOption, 0, len(legs))
	for _, leg := range legs {
		if leg.LegPropertyID == nil {
			opts = append(opts, packageLegOption{
				LegOrder: leg.LegOrder, DefaultNights: leg.DefaultNights,
				PropertyName: core.DerefString(leg.ThirdPartyName), ThirdPartyName: leg.ThirdPartyName,
			})
			continue
		}
		if *leg.LegPropertyID != prop.ID {
			if !slices.Contains(activeIDs, *leg.LegPropertyID) {
				return nil, false, nil
			}
			canBook, err := core.UserHasPropertyPermission(r, *leg.LegPropertyID, models.CurrentUser(r).ID, models.PermReservationsManage)
			if err != nil || !canBook {
				return nil, false, err
			}
		}
		p, err := model.Find[models.Property](r, *leg.LegPropertyID)
		if err != nil {
			return nil, false, err
		}
		if p.Status != models.PropertyLive {
			return nil, false, nil
		}
		legPlanID := planID
		if leg.PartnerRatePlanID != nil {
			legPlanID = *leg.PartnerRatePlanID
		}
		legPlan, err := model.Query[models.RatePlan]().WhereEq("property_id", p.ID).WhereEq("id", legPlanID).
			WhereEq("active", true).WhereNull("archived_at").First(r)
		if db.IsNotFound(err) || (err == nil && p.ID != prop.ID && !legPlan.IsComplimentary) {
			return nil, false, nil
		}
		if err != nil {
			return nil, false, err
		}
		unitTypeIDs, err := inventory.RatePlanUnitTypeIDs(r, legPlan)
		if err != nil {
			return nil, false, err
		}
		types, err := model.Query[models.UnitType]().WhereEq("property_id", p.ID).WhereIn("id", unitTypeIDs).
			WhereNull("archived_at").OrderBy("position").Get(r)
		if err != nil {
			return nil, false, err
		}
		opts = append(opts, packageLegOption{
			LegOrder: leg.LegOrder, PropertyID: new(p.ID), PropertyName: p.Name,
			DefaultNights: leg.DefaultNights, UnitTypes: types,
		})
	}
	return opts, true, nil
}

func mapPackageBookingErr(err error) *web.Response {
	switch {
	case errors.Is(err, ledger.ErrPackageNotFound), errors.Is(err, ledger.ErrPartnerAccessDenied), errors.Is(err, ledger.ErrPartnerNotInPackage), errors.Is(err, inventory.ErrRatePlanMismatch):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrPackageOverrideDenied):
		return web.Abort(http.StatusForbidden)
	case errors.Is(err, inventory.ErrPackageCompanyRate):
		return web.Invalid("company_id", err.Error())
	case errors.Is(err, inventory.ErrExternalReferenceRequired):
		return web.Invalid("external_reference", err.Error())
	case errors.Is(err, ledger.ErrCreditLimitExceeded):
		return web.Invalid("credit_override_reason", err.Error())
	case errors.Is(err, inventory.ErrDayUseAmount):
		return web.Invalid("override_total", err.Error())
	case errors.Is(err, ledger.ErrReasonRequired):
		return web.Invalid("override_reason", err.Error())
	case errors.Is(err, ledger.ErrSellerLegRequired), errors.Is(err, ledger.ErrPackageLegsOverlap),
		errors.Is(err, ledger.ErrHotelNameRequired), errors.Is(err, ledger.ErrPackageLinesRequired),
		errors.Is(err, ledger.ErrPartnerSourceMissing), errors.Is(err, inventory.ErrPackagePriceMissing),
		errors.Is(err, inventory.ErrPackageBelowInclusions), errors.Is(err, inventory.ErrNoAvailability),
		errors.Is(err, inventory.ErrAdultsExceedUnitMax), errors.Is(err, inventory.ErrChildAgesInvalid),
		errors.Is(err, inventory.ErrStayBedsInvalid), errors.Is(err, inventory.ErrStayAdultsInvalid),
		errors.Is(err, inventory.ErrChildPriceMissing), errors.Is(err, ledger.ErrActivityNotInPackage):
		return web.Invalid("legs", err.Error())
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	default:
		return web.Fail(err)
	}
}
