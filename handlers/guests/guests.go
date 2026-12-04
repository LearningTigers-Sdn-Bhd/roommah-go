package guests

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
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
	prop := appmiddleware.CurrentProperty(r)
	canViewDocs := appmiddleware.HasPermission(r, models.PermGuestsViewDocuments)

	items, err := actions.SearchGuests(r, prop.ID, r.URL.Query().Get("q"), canViewDocs)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Guests/Index", inertia.Props{
		"guests":    items,
		"query":     r.URL.Query().Get("q"),
		"canManage": appmiddleware.HasPermission(r, models.PermGuestsManage),
	})
}

func Show(r *web.Request) *web.Response {
	guestID, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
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

	return inertia.Render("Guests/Show", inertia.Props{
		"guest":            guest,
		"notes":            notes,
		"canManage":        appmiddleware.HasPermission(r, models.PermGuestsManage),
		"canViewDocuments": appmiddleware.HasPermission(r, models.PermGuestsViewDocuments),
		"canBlacklist":     appmiddleware.HasPermission(r, models.PermGuestsBlacklist),
		"canAnonymize":     appmiddleware.HasPermission(r, models.PermGuestsAnonymize),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[GuestForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	guest, err := actions.CreateGuest(r, prop, models.CurrentUser(r), toGuestInput(form))
	if err != nil {
		if errors.Is(err, actions.ErrGuestGenderInvalid) {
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
	prop := appmiddleware.CurrentProperty(r)
	guest, err := actions.UpdateGuest(r, prop, models.CurrentUser(r), guestID, toGuestInput(form))
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrGuestAnonymized) || errors.Is(err, actions.ErrGuestGenderInvalid) {
			return web.Invalid("name", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/"+prop.Code+"/guests/"+formatID(guest.ID)).With("status", "Guest updated.")
}

func toGuestInput(form GuestForm) actions.GuestInput {
	return actions.GuestInput{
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
