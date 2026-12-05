package adminbookingregistry

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/models"
)

type EntryForm struct {
	Kind       models.BookingRegistryKind   `json:"kind"`
	CategoryID *int64                       `json:"category_id"`
	Name       string                       `json:"name"`
	URL        string                       `json:"url"`
	Status     models.BookingRegistryStatus `json:"status"`
	Position   int                          `json:"position"`
}

func (f *EntryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.URL, rule.Max(2048)),
		rule.Field(&f.Position, rule.Min(0), rule.Max(9999)),
	)
}

func Index(r *web.Request) *web.Response {
	entries, err := booking.BookingRegistryEntries(r)
	if err != nil {
		return web.Fail(err)
	}
	categories, err := booking.BookingRegistryCategories(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/BookingRegistry", inertia.Props{
		"entries": entries, "categories": categories, "kinds": models.BookingRegistryKinds(), "statuses": models.BookingRegistryStatuses(),
	})
}

func Store(r *web.Request) *web.Response {
	return saveEntry(r, 0)
}

func Update(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("entry"), 10, 64)
	if err != nil || id < 1 {
		return web.Abort(http.StatusNotFound)
	}
	return saveEntry(r, id)
}

func saveEntry(r *web.Request, id int64) *web.Response {
	form, err := r.Validate[EntryForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = booking.SaveBookingRegistryEntry(r, models.CurrentUser(r), models.BookingRegistryEntry{
		ID: id, Kind: form.Kind, CategoryID: form.CategoryID, Name: form.Name, URL: form.URL, Status: form.Status, Position: form.Position,
	})
	return saveResponse(r, err)
}

func saveResponse(r *web.Request, err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case db.IsUniqueViolation(err):
		return web.Invalid("name", "An entry with these details is already in the registry.")
	case errors.Is(err, booking.ErrBookingRegistryChoice):
		return web.Invalid("kind", err.Error())
	case err != nil:
		return web.Fail(err)
	default:
		inertia.Flash(r, "toast", "Booking registry saved.")
		return web.Back()
	}
}
