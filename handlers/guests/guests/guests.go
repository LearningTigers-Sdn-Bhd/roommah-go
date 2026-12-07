package guests

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/einvoice"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type GuestForm struct {
	Name            string         `json:"name"`
	Email           *string        `json:"email"`
	Phone           *string        `json:"phone"`
	NationalityCode *string        `json:"nationality_code"`
	DateOfBirth     *date.Date     `json:"date_of_birth"`
	Gender          *models.Gender `json:"gender"`
	AddressLine1    *string        `json:"address_line1"`
	City            *string        `json:"city"`
	CountryCode     *string        `json:"country_code"`
}

func (f *GuestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	canViewDocs := guards.HasPermission(r, models.PermGuestsViewDocuments)

	items, err := ledger.SearchGuests(r, prop.ID, r.URL.Query().Get("q"), canViewDocs)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Guests/Index", inertia.Props{
		"guests":    items,
		"query":     r.URL.Query().Get("q"),
		"canManage": guards.HasPermission(r, models.PermGuestsManage),
	})
}

func Show(r *web.Request) *web.Response {
	guestID, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	guest, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	notes, err := model.Query[models.GuestNote]().WhereEq("guest_id", guest.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var taxDetails any
	if guards.HasPermission(r, models.PermEInvoiceManage) && !guest.IsAnonymized() {
		active, err := einvoice.Enabled(r, prop)
		if err != nil {
			return web.Fail(err)
		}
		if active {
			taxDetails = inertia.Props{
				"action": fmt.Sprintf("/p/%s/guests/%d/tax-details", prop.Code, guest.ID),
				"hasTin": guest.TaxNumberEncrypted != nil, "street": guest.AddressLine1, "city": guest.City,
				"country": guest.CountryCode, "state": guest.BillingState, "postcode": guest.BillingPostcode,
				"canEditDocument": guards.HasPermission(r, models.PermGuestsViewDocuments),
			}
		}
	}
	matches, err := ledger.MatchGuests(r, prop, ledger.GuestMatchInput{
		Name: guest.Name, Email: guest.Email, Phone: guest.Phone, DateOfBirth: guest.DateOfBirth, ExcludeGuestID: guest.ID,
	}, guards.HasPermission(r, models.PermGuestsViewDocuments))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Guests/Show", inertia.Props{
		"taxDetails":       taxDetails,
		"guest":            guest,
		"notes":            notes,
		"canManage":        guards.HasPermission(r, models.PermGuestsManage),
		"canViewDocuments": guards.HasPermission(r, models.PermGuestsViewDocuments),
		"canBlacklist":     guards.HasPermission(r, models.PermGuestsBlacklist),
		"canAnonymize":     guards.HasPermission(r, models.PermGuestsAnonymize),
		"matches":          matches,
		"guestsUrl":        "/p/" + prop.Code + "/guests",
		"canMerge":         guards.HasPermission(r, models.PermGuestsMerge) && !guest.IsAnonymized(),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[GuestForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	guest, err := ledger.CreateGuest(r, prop, models.CurrentUser(r), toGuestInput(form))
	if err != nil {
		if errors.Is(err, ledger.ErrGuestGenderInvalid) {
			return web.Invalid("gender", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/guests/"+formatID(guest.ID)).With("status", "Guest created.")
}

func Update(r *web.Request) *web.Response {
	guestID, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[GuestForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	guest, err := ledger.UpdateGuest(r, prop, models.CurrentUser(r), guestID, toGuestInput(form))
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ledger.ErrGuestAnonymized) || errors.Is(err, ledger.ErrGuestGenderInvalid) {
			return web.Invalid("name", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/guests/"+formatID(guest.ID)).With("status", "Guest updated.")
}

func toGuestInput(form GuestForm) ledger.GuestInput {
	return ledger.GuestInput{
		Name:            form.Name,
		Email:           form.Email,
		Phone:           form.Phone,
		NationalityCode: form.NationalityCode,
		DateOfBirth:     form.DateOfBirth,
		Gender:          form.Gender,
		AddressLine1:    form.AddressLine1,
		City:            form.City,
		CountryCode:     form.CountryCode,
	}
}

func formatID(id int64) string {
	return strconv.FormatInt(id, 10)
}
