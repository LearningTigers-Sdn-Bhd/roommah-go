package stays

import (
	"errors"
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/actions/transport"
	"app/features"
	"app/guards"
	"app/models"
)

type StoreStay struct {
	WalkInStatus              models.StayStatus                 `json:"walk_in_status"`
	EndTime                   string                            `json:"end_time"`
	PaymentMethodID           *int64                            `json:"payment_method_id"`
	PaymentReference          *string                           `json:"payment_reference"`
	StayType                  models.StayType                   `json:"stay_type"`
	StartTime                 string                            `json:"start_time"`
	Hours                     int                               `json:"hours"`
	OverrideTotal             *numeric.Decimal                  `json:"override_total"`
	OverrideReason            *string                           `json:"override_reason"`
	FreeStayKind              models.FreeStayKind               `json:"free_stay_kind"`
	OwnerUseOwnerID           *int64                            `json:"owner_use_owner_id"`
	UnitTypeID                int64                             `json:"unit_type_id"`
	UnitID                    *int64                            `json:"unit_id"`
	BedID                     *int64                            `json:"bed_id"`
	RatePlanID                int64                             `json:"rate_plan_id"`
	BookingSourceID           *int64                            `json:"booking_source_id"`
	CreditOverrideReason      *string                           `json:"credit_override_reason"`
	CompanyID                 *int64                            `json:"company_id"`
	MarketSegmentID           *int64                            `json:"market_segment_id"`
	SalesPersonID             *int64                            `json:"sales_person_id"`
	ExternalReference         *string                           `json:"external_reference"`
	ArrivalDate               date.Date                         `json:"arrival_date"`
	DepartureDate             date.Date                         `json:"departure_date"`
	Adults                    int                               `json:"adults"`
	Children                  int                               `json:"children"`
	ChildAges                 []int                             `json:"child_ages"`
	AddOns                    []ledger.StayAddOnInput           `json:"add_ons"`
	PackageActivities         []ledger.StayPackageActivityInput `json:"package_activities"`
	DeclinedAutoAddOns        []int64                           `json:"declined_auto_add_ons"`
	GuestName                 string                            `json:"guest_name"`
	GuestID                   *int64                            `json:"guest_id"`
	CreateGuestAnyway         bool                              `json:"create_guest_anyway"`
	GuestEmail                *string                           `json:"guest_email" transform:"lowercase"`
	GuestPhone                *string                           `json:"guest_phone"`
	Notes                     *string                           `json:"notes"`
	RestrictionOverrideReason *string                           `json:"restriction_override_reason"`
}

func (f *StoreStay) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CreditOverrideReason, rule.Max(500)),
		rule.Field(&f.UnitTypeID, rule.Required, rule.Min(1)),
		rule.Field(&f.RatePlanID, rule.Required, rule.Min(1)),
		rule.Field(&f.ArrivalDate, rule.Required),
		rule.Field(&f.OverrideReason, rule.Max(500)),
		rule.Field(&f.PaymentReference, rule.Max(255)),
		rule.Field(&f.Adults, rule.Min(0)),
		rule.Field(&f.GuestName, rule.Max(200)),
		rule.Field(&f.GuestEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.GuestPhone, rule.Max(40)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

type staySummary struct {
	ID            int64                  `json:"id"`
	Reference     string                 `json:"reference"`
	GuestName     string                 `json:"guestName"`
	UnitName      string                 `json:"unitName"`
	UnitTypeName  string                 `json:"unitTypeName"`
	RatePlanName  string                 `json:"ratePlanName"`
	ArrivalDate   string                 `json:"arrivalDate"`
	DepartureDate string                 `json:"departureDate"`
	StayLabel     string                 `json:"stayLabel"`
	Nights        int                    `json:"nights"`
	Adults        int                    `json:"adults"`
	Status        models.Badge           `json:"status"`
	FolioURL      string                 `json:"folioUrl"`
	PackageTag    *ledger.StayPackageTag `json:"packageTag,omitempty"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)

	stays, err := model.Query[models.Stay]().
		WhereEq("property_id", prop.ID).
		With("guest", "unit", "unit_type", "rate_plan").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	unitTypes, err := model.Query[models.UnitType]().
		WhereEq("property_id", prop.ID).
		WhereNull("archived_at").
		With("units").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	ratePlans, err := model.Query[models.RatePlan]().
		WhereEq("property_id", prop.ID).
		WhereEq("active", true).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries := buildStaySummaries(prop.Code, stays)
	if err := attachStayPackageTags(r, prop.ID, summaries); err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"stays":            summaries,
		"unitTypes":        unitTypes,
		"ratePlans":        ratePlans,
		"createUrl":        "/p/" + prop.Code + "/stays/create",
		"groupCreateUrl":   "/p/" + prop.Code + "/stay-groups/create",
		"packageCreateUrl": "/p/" + prop.Code + "/stays/package",
	}
	if guards.HasPermission(r, models.PermReservationsManage) && guards.HasPermission(r, models.PermFolioManual) {
		props["importUrl"] = "/p/" + prop.Code + "/stays/import"
	}
	return inertia.Render("Stays/Index", props)
}

func Show(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	summary, err := ledger.BuildStaySummary(r, prop, stayID)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"summary":                 summary,
		"dayUseLabel":             summary.Stay.DayUseHoursLabel(),
		"dayUseActions":           dayUseActions(prop, summary.Stay),
		"canManage":               guards.HasPermission(r, models.PermReservationsManage),
		"canOverrideCredit":       guards.HasPermission(r, models.PermCompanyCreditOverride),
		"canChangePrice":          guards.HasPermission(r, models.PermReservationsChangePrice),
		"canViewRegistrationCard": guards.HasPermission(r, models.PermRegistrationCardView),
		"folioUrl":                fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID),
		"registrationCardUrl":     fmt.Sprintf("/p/%s/stays/%d/registration-card", prop.Code, stayID),
		"conciergeLinkUrl":        fmt.Sprintf("/p/%s/stays/%d/concierge-link", prop.Code, stayID),
	}
	if modes, err := transport.Modes(r, prop); err != nil {
		return web.Fail(err)
	} else if slices.Contains(modes, models.TransportRoad) || (len(modes) > 0 && !summary.Stay.IsDayUse()) {
		props["transportUrl"] = fmt.Sprintf("/p/%s/stays/%d/transport", prop.Code, stayID)
	}
	if summary.Stay.StayGroupID != nil {
		props["groupUrl"] = fmt.Sprintf("/p/%s/stay-groups/%d", prop.Code, *summary.Stay.StayGroupID)
	}
	conversion, err := dayUseConversionProps(r, prop, summary.Stay)
	if err != nil {
		return web.Fail(err)
	}
	props["dayUseConversion"] = conversion
	if err := paymentScheduleProps(r, prop, summary.Stay, props); err != nil {
		return web.Fail(err)
	}
	addOns, err := ledger.StayAddOns(r, prop.ID, stayID)
	if err != nil {
		return web.Fail(err)
	}
	props["addOns"] = addOns
	if err := attachStayPackageProps(r, prop, summary.Stay, props); err != nil {
		return web.Fail(err)
	}
	if guards.HasPermission(r, models.PermReservationsManage) {
		if err := attachManageStayProps(r, prop, stayID, props); err != nil {
			return web.Fail(err)
		}
	}
	if guards.HasPermission(r, models.PermLocksView) || guards.HasPermission(r, models.PermReservationsManage) {
		if active, fErr := feature.For(prop).Active(r, features.DoorLocks); fErr == nil && active {
			if guards.HasPermission(r, models.PermLocksView) {
				props["doorPasscodes"] = loadStayPasscodeProps(r, prop.Code, prop.ID, stayID)
			}
			if keyCards, kErr := doorlocks.BuildStayKeyCardsView(r, prop, summary.Stay); kErr == nil && keyCards != nil {
				props["keyCards"] = keyCards
			}
			if labels := doorlocks.StayLockProviderLabels(r, prop, summary.Stay); len(labels) > 0 {
				props["lockProviders"] = labels
			}
		}
	}
	if active, fErr := feature.For(prop).Active(r, features.Facilities); fErr == nil && active {
		props["facilitiesUrl"] = fmt.Sprintf("/p/%s/stays/%d/facilities", prop.Code, stayID)
	}
	return inertia.Render("Stays/Show", props)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[StoreStay]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.ChildAges) > 50 || (form.Children != 0 && form.Children != len(form.ChildAges)) {
		return web.Invalid("child_ages", inventory.ErrChildAgesInvalid.Error())
	}
	if form.GuestID == nil && form.GuestName == "" {
		return web.Invalid("guest_name", "Enter a guest name.")
	}

	var walkIn *ledger.DayUseWalkIn
	if form.StayType == models.StayDayUse {
		if resp := validateDayUseResources(r, prop.ID, form); resp != nil {
			return resp
		}
		if form.WalkInStatus != "" {
			if form.WalkInStatus == models.StayCheckedOut && !guards.HasPermission(r, models.PermPaymentRecord) {
				return web.Abort(http.StatusForbidden)
			}
			walkIn = &ledger.DayUseWalkIn{Status: form.WalkInStatus, EndTime: form.EndTime, PaymentMethodID: form.PaymentMethodID, PaymentReference: form.PaymentReference}
		}
	}
	if resp := authorizeStayPriceOverride(r, prop.ID, &form); resp != nil {
		return resp
	}
	stay, err := ledger.CreateStay(r, prop, models.CurrentUser(r), ledger.CreateStayInput{
		StayType: form.StayType, StartTime: form.StartTime, Hours: form.Hours, DayUseWalkIn: walkIn,
		OverrideTotal: form.OverrideTotal, OverrideReason: form.OverrideReason,
		FreeStayKind: form.FreeStayKind, OwnerUseOwnerID: form.OwnerUseOwnerID,
		UnitTypeID:      form.UnitTypeID,
		UnitID:          form.UnitID,
		BedID:           form.BedID,
		RatePlanID:      form.RatePlanID,
		BookingSourceID: form.BookingSourceID,
		CompanyID:       form.CompanyID, CreditOverrideReason: form.CreditOverrideReason,
		MarketSegmentID:           form.MarketSegmentID,
		SalesPersonID:             form.SalesPersonID,
		ExternalReference:         form.ExternalReference,
		ArrivalDate:               form.ArrivalDate,
		DepartureDate:             form.DepartureDate,
		Adults:                    form.Adults,
		Children:                  max(form.Children, len(form.ChildAges)),
		ChildAges:                 form.ChildAges,
		AddOns:                    form.AddOns,
		PackageActivities:         form.PackageActivities,
		DeclinedAutoAddOns:        form.DeclinedAutoAddOns,
		GuestName:                 form.GuestName,
		GuestID:                   form.GuestID,
		CreateGuestAnyway:         form.CreateGuestAnyway,
		GuestEmail:                form.GuestEmail,
		GuestPhone:                form.GuestPhone,
		Notes:                     form.Notes,
		AllowRestrictionOverride:  guards.HasPermission(r, models.PermRatesOverride),
		RestrictionOverrideReason: form.RestrictionOverrideReason,
	})
	if err != nil {
		return mapCreateStayError(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Booking %s created.", stay.Reference))
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stay.ID))
}

func mapCreateStayError(err error) *web.Response {
	switch {
	case errors.Is(err, inventory.ErrDayUseBedType):
		return web.Invalid("unit_type_id", err.Error())
	case errors.Is(err, inventory.ErrDayUseTimes):
		return web.Invalid("start_time", err.Error())
	case errors.Is(err, inventory.ErrDayUsePlan), errors.Is(err, inventory.ErrDayUsePrice), errors.Is(err, inventory.ErrDayUseWindow):
		return web.Invalid("rate_plan_id", err.Error())
	case errors.Is(err, ledger.ErrReasonRequired):
		return web.Invalid("override_reason", err.Error())
	case errors.Is(err, inventory.ErrDayUseAmount):
		return web.Invalid("override_total", err.Error())
	case errors.Is(err, ledger.ErrDayUseEnd):
		return web.Invalid("end_time", err.Error())
	case errors.Is(err, ledger.ErrDayUseWalkInStatus):
		return web.Invalid("walk_in_status", err.Error())
	case errors.Is(err, ledger.ErrReferenceRequired):
		return web.Invalid("payment_reference", err.Error())
	case errors.Is(err, ledger.ErrMethodNotAvailable), errors.Is(err, ledger.ErrBalanceNotZero):
		return web.Invalid("payment_method_id", err.Error())
	case errors.Is(err, ledger.ErrDayUseDate), errors.Is(err, ledger.ErrDayUseWalkInDate), errors.Is(err, ledger.ErrDayUseAuditPending):
		return web.Invalid("arrival_date", err.Error())
	case errors.Is(err, ledger.ErrDayUseUnit):
		return web.Invalid("unit_id", err.Error())
	case errors.Is(err, ledger.ErrDayUseOptions):
		return web.Invalid("stay_type", err.Error())
	case errors.Is(err, ledger.ErrCreditLimitExceeded):
		return web.Invalid("credit_override_reason", err.Error())
	case errors.Is(err, ledger.ErrBookingCompany):
		return web.Invalid("company_id", err.Error())
	case errors.Is(err, ledger.ErrStayGuestUnavailable):
		return web.Invalid("guest_name", err.Error())
	case ledger.IsStayAddOnError(err):
		return web.Invalid("add_ons", err.Error())
	case errors.Is(err, ledger.ErrMarketSegmentUnavailable):
		return web.Invalid("market_segment_id", err.Error())
	case errors.Is(err, ledger.ErrSalesPersonUnavailable):
		return web.Invalid("sales_person_id", err.Error())
	case errors.Is(err, inventory.ErrChildAgesInvalid), errors.Is(err, inventory.ErrChildPriceMissing):
		return web.Invalid("child_ages", err.Error())
	case errors.Is(err, ledger.ErrOwnerUseOwner), errors.Is(err, ledger.ErrFreeStayKind):
		return web.Invalid("owner_use_owner_id", err.Error())
	case errors.Is(err, inventory.ErrInvalidStayDates):
		return web.Invalid("departure_date", err.Error())
	case errors.Is(err, inventory.ErrAdultsExceedUnitMax), errors.Is(err, inventory.ErrStayAdultsInvalid):
		return web.Invalid("adults", err.Error())
	case errors.Is(err, inventory.ErrRatePlanMismatch), errors.Is(err, inventory.ErrRateMissing), errors.Is(err, inventory.ErrRestrictionBlocked):
		return web.Invalid("rate_plan_id", err.Error())
	case errors.Is(err, inventory.ErrExternalReferenceRequired):
		return web.Invalid("external_reference", err.Error())
	case errors.Is(err, inventory.ErrBookingSourceInvalid):
		return web.Invalid("booking_source_id", err.Error())
	case errors.Is(err, inventory.ErrUnitNotAvailable):
		return web.Invalid("unit_id", err.Error())
	case errors.Is(err, inventory.ErrBedNotAvailable):
		return web.Invalid("bed_id", err.Error())
	case errors.Is(err, inventory.ErrNoAvailability):
		return web.Invalid("unit_type_id", err.Error())
	case db.IsNotFound(err):
		return web.Invalid("unit_type_id", "Unit type was not found for this property.")
	default:
		if resp := mapPackageCreateStayError(err); resp != nil {
			return resp
		}
		return web.Fail(err)
	}
}

func buildStaySummaries(code string, stays []models.Stay) []staySummary {
	out := make([]staySummary, 0, len(stays))
	for _, s := range stays {
		summary := staySummary{
			ID:            s.ID,
			Reference:     s.Reference,
			ArrivalDate:   s.ArrivalDate.String(),
			DepartureDate: s.DepartureDate.String(),
			StayLabel:     s.DayUseLabel(),
			Nights:        s.ArrivalDate.DaysUntil(s.DepartureDate),
			Adults:        s.Adults,
			Status:        s.Status.Badge(),
			FolioURL:      fmt.Sprintf("/p/%s/stays/%d/folio", code, s.ID),
		}
		if s.Guest != nil {
			summary.GuestName = s.Guest.Name
		}
		if s.Unit != nil {
			summary.UnitName = s.Unit.Name
		}
		if s.UnitType != nil {
			summary.UnitTypeName = s.UnitType.Name
		}
		if s.RatePlan != nil {
			summary.RatePlanName = s.RatePlan.Name
			if s.IsDayUse() && s.RatePlan.PricingBasis != models.PricingDayUse && !s.RatePlan.IsDayPackage() {
				summary.RatePlanName = "Entered price"
			}
		}
		out = append(out, summary)
	}
	return out
}
