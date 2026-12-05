package staytimelinepreviews

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/operations"
	"app/guards"
)

type PreviewForm struct {
	UnitID        int64     `json:"unit_id"`
	ArrivalDate   date.Date `json:"arrival_date"`
	DepartureDate date.Date `json:"departure_date"`
}

func (f *PreviewForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UnitID, rule.Required, rule.Min(1)),
		rule.Field(&f.ArrivalDate, rule.Required),
		rule.Field(&f.DepartureDate, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PreviewForm]()
	if err != nil {
		return web.Fail(err)
	}

	prop := guards.CurrentProperty(r)
	preview, err := operations.PreviewStayTimeline(r, prop, stayID, operations.TimelineEditInput{
		UnitID:        form.UnitID,
		ArrivalDate:   form.ArrivalDate,
		DepartureDate: form.DepartureDate,
	})
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(preview)
}
