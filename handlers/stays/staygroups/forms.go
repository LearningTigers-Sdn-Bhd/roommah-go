package staygroups

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type UnitForm struct {
	UnitTypeID                int64                   `json:"unit_type_id"`
	RatePlanID                int64                   `json:"rate_plan_id"`
	UnitID                    *int64                  `json:"unit_id"`
	BedID                     *int64                  `json:"bed_id"`
	WholeUnitID               *int64                  `json:"whole_unit_id"`
	Beds                      int                     `json:"beds"`
	BedIDs                    []int64                 `json:"bed_ids"`
	ArrivalDate               date.Date               `json:"arrival_date"`
	DepartureDate             date.Date               `json:"departure_date"`
	Adults                    int                     `json:"adults"`
	Children                  int                     `json:"children"`
	ChildAges                 []int                   `json:"child_ages"`
	AddOns                    []ledger.StayAddOnInput `json:"add_ons"`
	DeclinedAutoAddOns        []int64                 `json:"declined_auto_add_ons"`
	DiscountID                *int64                  `json:"discount_id"`
	OverrideTotal             *numeric.Decimal        `json:"override_total"`
	OverrideReason            *string                 `json:"override_reason"`
	RestrictionOverrideReason *string                 `json:"restriction_override_reason"`
	LateArrivalExpected       bool                    `json:"late_arrival_expected"`
}

func (f UnitForm) Input(r *web.Request) ledger.CreateStayInput {
	return ledger.CreateStayInput{
		UnitTypeID: f.UnitTypeID, RatePlanID: f.RatePlanID, UnitID: f.UnitID,
		BedID: f.BedID, WholeUnitID: f.WholeUnitID, Beds: f.Beds, BedIDs: f.BedIDs,
		ArrivalDate: f.ArrivalDate, DepartureDate: f.DepartureDate,
		Adults: f.Adults, Children: f.Children, ChildAges: f.ChildAges,
		AddOns: f.AddOns, DeclinedAutoAddOns: f.DeclinedAutoAddOns,
		DiscountID: f.DiscountID, OverrideTotal: f.OverrideTotal, OverrideReason: f.OverrideReason,
		LateArrivalExpected: f.LateArrivalExpected, RestrictionOverrideReason: f.RestrictionOverrideReason,
		AllowRestrictionOverride: guards.HasPermission(r, models.PermRatesOverride),
	}
}

type GroupForm struct {
	BookerID             int64              `json:"booker_id"`
	Name                 *string            `json:"name"`
	BillingMode          models.BillingMode `json:"billing_mode"`
	CreditOverrideReason *string            `json:"credit_override_reason"`
	CompanyID            *int64             `json:"company_id"`
	BookingSourceID      *int64             `json:"booking_source_id"`
	ExternalReference    *string            `json:"external_reference"`
	Units                []UnitForm         `json:"units"`
}

func (f *GroupForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Max(200)), rule.Field(&f.CreditOverrideReason, rule.Max(500)), rule.Field(&f.ExternalReference, rule.Max(255)))
}

func invalidGroup(err error) *web.Response {
	var unit *ledger.GroupUnitError
	switch {
	case errors.As(err, &unit):
		if db.IsNotFound(unit.Err) {
			unit.Err = inventory.ErrRatePlanMismatch
		}
		if errors.Is(unit.Err, ledger.ErrWholeUnitNotFound) || errors.Is(unit.Err, ledger.ErrWholeUnitNotFree) {
			return web.Invalid("whole_unit_id", unit.Err.Error())
		}
		return web.Invalid("units", unit.Error())
	case errors.Is(err, ledger.ErrGroupBookerInvalid):
		return web.Invalid("booker_id", err.Error())
	case errors.Is(err, ledger.ErrCreditLimitExceeded):
		return web.Invalid("credit_override_reason", err.Error())
	case errors.Is(err, ledger.ErrBookingCompany):
		return web.Invalid("company_id", err.Error())
	case errors.Is(err, ledger.ErrGroupBillingMode), errors.Is(err, ledger.ErrMasterHasPayments):
		return web.Invalid("billing_mode", err.Error())
	case errors.Is(err, inventory.ErrBookingSourceInvalid):
		return web.Invalid("booking_source_id", err.Error())
	case errors.Is(err, inventory.ErrExternalReferenceRequired):
		return web.Invalid("external_reference", err.Error())
	case errors.Is(err, ledger.ErrGroupUnitsRequired), errors.Is(err, ledger.ErrGroupClosed):
		return web.Invalid("units", err.Error())
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	default:
		return web.Fail(err)
	}
}
