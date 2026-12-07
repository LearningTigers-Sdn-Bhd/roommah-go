package bookingsources

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type SourceForm struct {
	Name         string                   `json:"name"`
	Type         models.BookingSourceType `json:"type"`
	IsActive     bool                     `json:"is_active"`
	BadgeIcon    *string                  `json:"badge_icon"`
	BadgeLetters *string                  `json:"badge_letters"`
	BadgeColor   string                   `json:"badge_color"`
}

func (f *SourceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	sources, err := model.Query[models.BookingSource]().
		WhereEq("property_id", prop.ID).WhereNull("deleted_at").
		OrderBy("is_system").OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/BookingSources", inertia.Props{"sources": sources, "marketSegmentsUrl": "/p/" + prop.Code + "/settings/market-segments"})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SourceForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.CreateBookingSource(r, prop, models.CurrentUser(r), ledger.BookingSourceInput{
		Name: form.Name, Type: form.Type, IsActive: true,
		BadgeIcon: form.BadgeIcon, BadgeLetters: form.BadgeLetters, BadgeColor: form.BadgeColor,
	})
	if err != nil {
		return sourceError(err)
	}

	return web.Redirect("/p/"+prop.Code+"/settings/booking-sources").With("status", "Booking source created.")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("source")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SourceForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	_, err = ledger.UpdateBookingSource(r, prop, models.CurrentUser(r), id, ledger.BookingSourceInput{
		Name: form.Name, Type: form.Type, IsActive: form.IsActive,
		BadgeIcon: form.BadgeIcon, BadgeLetters: form.BadgeLetters, BadgeColor: form.BadgeColor,
	})
	if err != nil {
		return sourceError(err)
	}

	return web.Redirect("/p/"+prop.Code+"/settings/booking-sources").With("status", "Booking source updated.")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("source")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	if err := ledger.DeleteBookingSource(r, prop, models.CurrentUser(r), id); err != nil {
		return sourceError(err)
	}

	return web.Redirect("/p/"+prop.Code+"/settings/booking-sources").With("status", "Booking source deleted.")
}

func sourceError(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	switch {
	case errors.Is(err, ledger.ErrBookingSourceNameTaken),
		errors.Is(err, ledger.ErrBookingSourceTypeInvalid),
		errors.Is(err, ledger.ErrBookingSourceSystemLock),
		errors.Is(err, ledger.ErrBookingSourceInUse):
		return web.Invalid("name", err.Error())
	default:
		return web.Fail(err)
	}
}
