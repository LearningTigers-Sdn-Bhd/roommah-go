package stays

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/features"
	appmiddleware "app/middleware"
	"app/models"
	"app/services"
)

type StoreStay struct {
	UnitTypeID                int64     `json:"unit_type_id"`
	UnitID                    *int64    `json:"unit_id"`
	RatePlanID                int64     `json:"rate_plan_id"`
	BookingSourceID           *int64    `json:"booking_source_id"`
	ExternalReference         *string   `json:"external_reference"`
	ArrivalDate               date.Date `json:"arrival_date"`
	DepartureDate             date.Date `json:"departure_date"`
	Adults                    int       `json:"adults"`
	Children                  int       `json:"children"`
	GuestName                 string    `json:"guest_name"`
	GuestEmail                *string   `json:"guest_email" transform:"lowercase"`
	GuestPhone                *string   `json:"guest_phone"`
	Notes                     *string   `json:"notes"`
	RestrictionOverrideReason *string   `json:"restriction_override_reason"`
}

func (f *StoreStay) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UnitTypeID, rule.Required, rule.Min(1)),
		rule.Field(&f.RatePlanID, rule.Required, rule.Min(1)),
		rule.Field(&f.ArrivalDate, rule.Required),
		rule.Field(&f.DepartureDate, rule.Required),
		rule.Field(&f.Adults, rule.Required, rule.Min(1)),
		rule.Field(&f.GuestName, rule.Required, rule.Max(200)),
		rule.Field(&f.GuestEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.GuestPhone, rule.Max(40)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

type staySummary struct {
	ID            int64        `json:"id"`
	Reference     string       `json:"reference"`
	GuestName     string       `json:"guestName"`
	UnitName      string       `json:"unitName"`
	UnitTypeName  string       `json:"unitTypeName"`
	RatePlanName  string       `json:"ratePlanName"`
	ArrivalDate   string       `json:"arrivalDate"`
	DepartureDate string       `json:"departureDate"`
	Nights        int          `json:"nights"`
	Adults        int          `json:"adults"`
	Status        models.Badge `json:"status"`
	FolioURL      string       `json:"folioUrl"`
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)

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

	return inertia.Render("Stays/Index", inertia.Props{
		"stays":     buildStaySummaries(prop.Code, stays),
		"unitTypes": unitTypes,
		"ratePlans": ratePlans,
		"createUrl": "/p/" + prop.Code + "/stays/create",
	})
}

type CreateQuery struct {
	UnitID    int64  `json:"unit_id"`
	Arrival   string `json:"arrival"`
	Departure string `json:"departure"`
}

func Create(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	q, _ := r.Query[CreateQuery]()

	unitTypes, err := model.Query[models.UnitType]().
		WhereEq("property_id", prop.ID).
		WhereNull("archived_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	units, err := model.Query[models.Unit]().
		WhereEq("property_id", prop.ID).
		WhereEq("status", models.UnitAvailable).
		OrderBy("name").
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

	arrival := prop.BusinessDate
	if q.Arrival != "" {
		if parsed, err := date.Parse(q.Arrival); err == nil && !parsed.Before(prop.BusinessDate) {
			arrival = parsed
		}
	}
	departure := arrival.AddDays(2)
	if q.Departure != "" {
		if parsed, err := date.Parse(q.Departure); err == nil && parsed.After(arrival) {
			departure = parsed
		}
	}
	var prefillUnitID *int64
	var prefillUnitTypeID *int64
	if q.UnitID > 0 {
		for _, u := range units {
			if u.ID == q.UnitID {
				prefillUnitID = new(u.ID)
				prefillUnitTypeID = new(u.UnitTypeID)
				break
			}
		}
	}

	return inertia.Render("Stays/Create", inertia.Props{
		"unitTypes": unitTypes,
		"units":     units,
		"ratePlans": ratePlans,
		"defaults": map[string]any{
			"arrivalDate":   arrival.String(),
			"departureDate": departure.String(),
			"adults":        2,
			"unitId":        prefillUnitID,
			"unitTypeId":    prefillUnitTypeID,
		},
		"storeUrl": "/p/" + prop.Code + "/stays",
		"indexUrl": "/p/" + prop.Code + "/stays",
	})
}

func Show(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	summary, err := actions.BuildStaySummary(r, prop, stayID)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"summary":                 summary,
		"canManage":               appmiddleware.HasPermission(r, models.PermReservationsManage),
		"canChangePrice":          appmiddleware.HasPermission(r, models.PermReservationsChangePrice),
		"canViewRegistrationCard": appmiddleware.HasPermission(r, models.PermRegistrationCardView),
		"folioUrl":                fmt.Sprintf("/p/%s/stays/%d/folio", prop.Code, stayID),
		"registrationCardUrl":     fmt.Sprintf("/p/%s/stays/%d/registration-card", prop.Code, stayID),
		"conciergeLinkUrl":        fmt.Sprintf("/p/%s/stays/%d/concierge-link", prop.Code, stayID),
	}
	if appmiddleware.HasPermission(r, models.PermLocksView) {
		if active, fErr := feature.For(prop).Active(r, features.DoorLocks); fErr == nil && active {
			props["doorPasscodes"] = loadStayPasscodeProps(r, prop.Code, prop.ID, stayID)
		}
	}
	return inertia.Render("Stays/Show", props)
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
		"canManage":        appmiddleware.HasPermission(r, models.PermLocksManage),
		"ttlockConfigured": services.From(r).TTLockConfigured(),
		"syncUrl":          fmt.Sprintf("/p/%s/stays/%d/passcodes/sync", code, stayID),
	}
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[StoreStay]()
	if err != nil {
		return web.Fail(err)
	}

	stay, err := actions.CreateStay(r, prop, models.CurrentUser(r), actions.CreateStayInput{
		UnitTypeID:                form.UnitTypeID,
		UnitID:                    form.UnitID,
		RatePlanID:                form.RatePlanID,
		BookingSourceID:           form.BookingSourceID,
		ExternalReference:         form.ExternalReference,
		ArrivalDate:               form.ArrivalDate,
		DepartureDate:             form.DepartureDate,
		Adults:                    form.Adults,
		Children:                  form.Children,
		GuestName:                 form.GuestName,
		GuestEmail:                form.GuestEmail,
		GuestPhone:                form.GuestPhone,
		Notes:                     form.Notes,
		AllowRestrictionOverride:  appmiddleware.HasPermission(r, models.PermRatesOverride),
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
	case errors.Is(err, actions.ErrInvalidStayDates):
		return web.Invalid("departure_date", err.Error())
	case errors.Is(err, actions.ErrAdultsExceedUnitMax):
		return web.Invalid("adults", err.Error())
	case errors.Is(err, actions.ErrRatePlanMismatch), errors.Is(err, actions.ErrRateMissing), errors.Is(err, actions.ErrRestrictionBlocked):
		return web.Invalid("rate_plan_id", err.Error())
	case errors.Is(err, actions.ErrExternalReferenceRequired):
		return web.Invalid("external_reference", err.Error())
	case errors.Is(err, actions.ErrBookingSourceInvalid):
		return web.Invalid("booking_source_id", err.Error())
	case errors.Is(err, actions.ErrUnitNotAvailable):
		return web.Invalid("unit_id", err.Error())
	case errors.Is(err, actions.ErrNoAvailability):
		return web.Invalid("unit_type_id", err.Error())
	case db.IsNotFound(err):
		return web.Invalid("unit_type_id", "Unit type was not found for this property.")
	default:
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
		}
		out = append(out, summary)
	}
	return out
}
