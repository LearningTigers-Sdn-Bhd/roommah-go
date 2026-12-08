package paststays

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type storePayload struct {
	StayType          models.StayType `json:"stay_type"`
	OverrideTotal     string          `json:"override_total"`
	Mode              string          `json:"mode"`
	AlreadyCheckedOut bool            `json:"already_checked_out"`
	UnitTypeID        int64           `json:"unit_type_id"`
	UnitID            *int64          `json:"unit_id"`
	RatePlanID        int64           `json:"rate_plan_id"`
	BookingSourceID   *int64          `json:"booking_source_id"`
	ArrivalDate       string          `json:"arrival_date"`
	ArrivalTime       string          `json:"arrival_time"`
	DepartureDate     string          `json:"departure_date"`
	DepartureTime     string          `json:"departure_time"`
	Adults            int             `json:"adults"`
	Children          int             `json:"children"`
	GuestID           *int64          `json:"guest_id"`
	GuestName         string          `json:"guest_name"`
	GuestEmail        *string         `json:"guest_email"`
	GuestPhone        *string         `json:"guest_phone"`
	Reason            string          `json:"reason"`
	OldFolio          string          `json:"old_folio"`
	OpeningAmount     string          `json:"opening_amount"`
	LegacyNumber      string          `json:"legacy_number"`
}

func CreatePast(r *web.Request) *web.Response     { return renderCreate(r, ledger.PastModePast) }
func CreateMigrated(r *web.Request) *web.Response { return renderCreate(r, ledger.PastModeMigrated) }
func CreateOld(r *web.Request) *web.Response      { return renderCreate(r, ledger.PastModeOld) }

func renderCreate(r *web.Request, mode ledger.PastStayMode) *web.Response {
	prop := guards.CurrentProperty(r)
	goLive, inWindow, err := ledger.MigrationWindowInfo(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	if (mode == ledger.PastModeMigrated || mode == ledger.PastModeOld) && !inWindow {
		inertia.Flash(r, "toast", ledger.ErrMigrationWindowClosed.Error())
		return web.Redirect(fmt.Sprintf("/p/%s/stays/past", prop.Code))
	}
	unitTypes, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	units, err := model.Query[models.Unit]().WhereEq("property_id", prop.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	ratePlans, err := inventory.StaffRatePlanOptions(r, prop.ID, true)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Stays/CreatePast", inertia.Props{
		"mode":                 string(mode),
		"stayTypes":            models.StayTypeOptions(),
		"goLiveDate":           goLive.String(),
		"businessDate":         prop.BusinessDate.String(),
		"canEnterMigratedStay": inWindow,
		"unitTypes":            unitTypes,
		"units":                units,
		"ratePlans":            ratePlans,
		"storeUrl":             fmt.Sprintf("/p/%s/stays/past", prop.Code),
		"staysUrl":             fmt.Sprintf("/p/%s/stays", prop.Code),
	})
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	payload, err := r.Bind[storePayload]()
	if err != nil {
		return web.Fail(err)
	}
	input, err := buildPastStayInput(payload)
	if err != nil {
		return web.Invalid("past_stay", err.Error())
	}
	var res ledger.PastStayResult
	switch input.Mode {
	case ledger.PastModePast:
		res, err = ledger.CreatePastStay(r, prop, models.CurrentUser(r), input)
	case ledger.PastModeMigrated:
		res, err = ledger.CreateMigratedStay(r, prop, models.CurrentUser(r), input)
	case ledger.PastModeOld:
		res, err = ledger.CreateOldStay(r, prop, models.CurrentUser(r), input)
	default:
		return web.Invalid("mode", ledger.ErrPastStayModeInvalid.Error())
	}
	if err != nil {
		if isPastStayInputError(err) {
			return web.Invalid("past_stay", err.Error())
		}
		return web.Fail(err)
	}
	switch input.Mode {
	case ledger.PastModeOld:
		inertia.Flash(r, "toast", fmt.Sprintf("Old stay %s created.", res.Stay.Reference))
		return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", prop.Code, res.Stay.ID))
	case ledger.PastModeMigrated:
		if input.OldFolioMode == ledger.OldFolioCopyLineByLine {
			return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/old-folio", prop.Code, res.Stay.ID))
		}
		return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, res.Stay.ID))
	default:
		return web.Redirect(fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, res.Stay.ID))
	}
}

func buildPastStayInput(p storePayload) (ledger.PastStayInput, error) {
	arr, err := date.Parse(strings.TrimSpace(p.ArrivalDate))
	if err != nil {
		return ledger.PastStayInput{}, inventory.ErrInvalidStayDates
	}
	dep, err := date.Parse(strings.TrimSpace(p.DepartureDate))
	if err != nil && p.StayType != models.StayDayUse {
		return ledger.PastStayInput{}, inventory.ErrInvalidStayDates
	}
	mode := ledger.PastStayMode(strings.TrimSpace(p.Mode))
	if mode == "" {
		mode = ledger.PastModePast
	}
	adults := p.Adults
	if adults == 0 {
		adults = 1
	}
	openingAmt, err := ledger.ParseOptionalSignedAmount(p.OpeningAmount)
	if err != nil {
		return ledger.PastStayInput{}, err
	}
	entered, err := ledger.ParseOptionalSignedAmount(p.OverrideTotal)
	if err != nil {
		return ledger.PastStayInput{}, err
	}
	return ledger.PastStayInput{
		CreateStayInput: ledger.CreateStayInput{
			StayType: p.StayType, OverrideTotal: entered, OverrideReason: &p.Reason,
			UnitTypeID: p.UnitTypeID, UnitID: p.UnitID, RatePlanID: p.RatePlanID,
			BookingSourceID: p.BookingSourceID, ArrivalDate: arr, DepartureDate: dep,
			Adults: adults, Children: p.Children, GuestID: p.GuestID, GuestName: p.GuestName,
			GuestEmail: p.GuestEmail, GuestPhone: p.GuestPhone,
		},
		Mode: mode, AlreadyCheckedOut: p.AlreadyCheckedOut,
		ArrivalTime: p.ArrivalTime, DepartureTime: p.DepartureTime, Reason: p.Reason,
		OldFolioMode:  ledger.OldFolioMode(strings.TrimSpace(p.OldFolio)),
		OpeningAmount: openingAmt, LegacyNumber: p.LegacyNumber,
	}, nil
}

func isPastStayInputError(err error) bool {
	for _, target := range []error{
		ledger.ErrPastStayReasonRequired, ledger.ErrPastStayUnitRequired, ledger.ErrArrivalNotPast,
		ledger.ErrArrivalBeforeGoLive, ledger.ErrArrivalNotBeforeGoLive, ledger.ErrDepartureNotAfterToday,
		ledger.ErrDepartureAfterToday, ledger.ErrDepartureBeforeGoLive, ledger.ErrDepartureNotBeforeGoLive,
		ledger.ErrPastStayModeInvalid, ledger.ErrOldFolioModeInvalid, ledger.ErrMigrationWindowClosed,
		ledger.ErrOpeningAmount, ledger.ErrDayUsePastStatus, ledger.ErrDayUseEnd, ledger.ErrDayUseAction, ledger.ErrDayUseOptions,
		inventory.ErrPackagePriceMissing, inventory.ErrPackageBelowInclusions, inventory.ErrDayUsePrice, inventory.ErrDayUseAmount, inventory.ErrDayUsePlan, inventory.ErrDayUseBedType, ledger.ErrBusinessDateClosed, ledger.ErrBusinessDateAuditing,
		inventory.ErrInvalidStayDates, inventory.ErrUnitNotAvailable, inventory.ErrRateMissing,
		inventory.ErrAdultsExceedUnitMax, inventory.ErrRateUnitTypeNotLinked,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}
