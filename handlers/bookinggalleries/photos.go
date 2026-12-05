package bookinggalleries

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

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

type PhotoForm struct {
	AltText  string `json:"alt_text"`
	Position int    `json:"position"`
	Active   bool   `json:"active"`
}

func (f *PhotoForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AltText, rule.Required, rule.Max(180)), rule.Field(&f.Position, rule.Min(0), rule.Max(9999)))
}

type UploadForm struct {
	PhotoForm
	Image *web.Upload `json:"image"`
}

func (f *UploadForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AltText, rule.Required, rule.Max(180)), rule.Field(&f.Position, rule.Min(0), rule.Max(9999)),
		rule.Field(&f.Image, rule.Required, rule.Mimes("image/jpeg", "image/png", "image/webp"), rule.Max(actions.BookingUnitPhotoBytes/1024)))
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	id, _ := strconv.ParseInt(r.PathValue("unitType"), 10, 64)
	kind, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("id", id).WhereNull("archived_at").First(r)
	if err != nil {
		return photoError(err)
	}
	photos, err := actions.StaffBookingUnitPhotos(r, prop, id)
	if err != nil {
		return web.Fail(err)
	}
	amenities, err := actions.BookingRegistryPicks(r, prop.ID, &id)
	if err != nil {
		return web.Fail(err)
	}
	base := "/p/" + prop.Code + "/settings/booking-website"
	return inertia.Render("Settings/BookingGallery", inertia.Props{
		"title": kind.Name, "photos": photos, "amenities": amenities, "base": base, "unitBase": fmt.Sprintf("%s/units/%d", base, id),
	})
}

func Store(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("unitType"), 10, 64)
	if id < 1 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UploadForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Image == nil {
		return web.Invalid("image", actions.ErrBookingPhotoInvalid.Error())
	}
	file, err := form.Image.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, actions.BookingUnitPhotoBytes+1))
	if err != nil {
		return web.Fail(err)
	}
	err = actions.StoreBookingUnitPhoto(r, appmiddleware.CurrentProperty(r), models.CurrentUser(r), models.BookingUnitPhoto{
		UnitTypeID: id, AltText: form.AltText, Position: form.Position,
	}, data)
	return photoError(err)
}

func Update(r *web.Request) *web.Response {
	unitID, photoID := photoIDs(r)
	if unitID < 1 || photoID < 1 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[PhotoForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = actions.UpdateBookingUnitPhoto(r, appmiddleware.CurrentProperty(r), models.CurrentUser(r), models.BookingUnitPhoto{
		ID: photoID, UnitTypeID: unitID, AltText: form.AltText, Position: form.Position, Active: form.Active,
	})
	return photoError(err)
}

func photoError(err error) *web.Response {
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, actions.ErrBookingPhotoInvalid), errors.Is(err, actions.ErrBookingPhotoLimit):
		return web.Invalid("image", err.Error())
	case err != nil:
		return web.Fail(err)
	default:
		return web.Back()
	}
}
