package bookingcontent

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type ContentForm struct {
	Kind        models.BookingContentKind `json:"kind"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	URL         string                    `json:"url"`
	Active      bool                      `json:"active"`
}

func (f *ContentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(string(models.BookingAmenity), string(models.BookingNearby))),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.URL, rule.Max(2048)),
	)
}

func Store(r *web.Request) *web.Response {
	return save(r, 0)
}

func Update(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("item"), 10, 64)
	if err != nil || id < 1 {
		return web.Abort(http.StatusNotFound)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[ContentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.URL != "" && !actions.SafeBookingURL(form.URL) {
		return web.Invalid("url", "Enter an HTTPS link.")
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		content := models.BookingContent{PropertyID: prop.ID}
		if id != 0 {
			var err error
			content, err = model.Query[models.BookingContent]().WhereEq("id", id).WhereEq("property_id", prop.ID).First(ctx)
			if err != nil {
				return err
			}
		}
		content.Kind, content.Name, content.Description, content.URL = form.Kind, form.Name, form.Description, form.URL
		content.Active = form.Active
		if id == 0 {
			err = model.Create(ctx, &content)
		} else {
			err = model.Save(ctx, &content)
		}
		if err != nil {
			return err
		}
		return actions.LogActivity(ctx, &prop.ID, models.CurrentUser(r), "booking-website.content-updated", "booking_content", content.ID, map[string]any{
			"kind": content.Kind, "name": content.Name, "active": content.Active,
		})
	})
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
