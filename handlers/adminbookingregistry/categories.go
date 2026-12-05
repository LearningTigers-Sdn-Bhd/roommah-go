package adminbookingregistry

import (
	"net/http"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/models"
)

type CategoryForm struct {
	Kind     models.BookingRegistryKind `json:"kind"`
	Name     string                     `json:"name"`
	Position int                        `json:"position"`
}

func (f *CategoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Position, rule.Min(0), rule.Max(9999)),
	)
}

func StoreCategory(r *web.Request) *web.Response {
	return saveCategory(r, 0)
}

func UpdateCategory(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("category"), 10, 64)
	if err != nil || id < 1 {
		return web.Abort(http.StatusNotFound)
	}
	return saveCategory(r, id)
}

func saveCategory(r *web.Request, id int64) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = booking.SaveBookingAmenityCategory(r, models.CurrentUser(r), models.BookingAmenityCategory{
		ID: id, Name: form.Name, Kind: form.Kind, Position: form.Position,
	})
	return saveResponse(r, err)
}
