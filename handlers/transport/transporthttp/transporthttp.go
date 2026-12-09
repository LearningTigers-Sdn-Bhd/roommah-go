package transporthttp

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/models"
)

func Base(r *web.Request) string { return "/p/" + guards.CurrentProperty(r).Code }

func Fail(err error) *web.Response {
	var refusal *transport.Refusal
	switch {
	case errors.Is(err, transport.ErrNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.As(err, &refusal):
		return web.Invalid(refusal.Field, refusal.Message)
	default:
		return web.Fail(err)
	}
}

func Saved(r *web.Request, url string, err error) *web.Response {
	if err != nil {
		return Fail(err)
	}
	return web.Redirect(url)
}

func ChargeWarning(r *web.Request, kept bool) {
	if kept {
		inertia.Flash(r, "toast", transport.PostedChargeWarning)
	}
}

func BoardURL(r *web.Request, mode models.TransportMode, day date.Date) string {
	page := "/transfers"
	if mode == models.TransportBoat {
		page = "/boats"
	}
	if day.IsZero() {
		return Base(r) + page
	}
	return Base(r) + page + "?date=" + day.String()
}

func BoardRedirect(r *web.Request, mode models.TransportMode, day date.Date, err error) *web.Response {
	if err != nil {
		return Fail(err)
	}
	return web.Redirect(BoardURL(r, mode, day))
}

func BoardDate(r *web.Request) (date.Date, error) {
	query, err := r.Query[struct {
		Date string `json:"date"`
	}]()
	if err != nil {
		return date.Date{}, err
	}
	if query.Date == "" {
		return guards.CurrentProperty(r).BusinessDate, nil
	}
	day, err := date.Parse(query.Date)
	if err != nil {
		return day, &transport.Refusal{Field: "date", Message: "Choose a valid date."}
	}
	return day, nil
}

func StayURL(r *web.Request, id int64) string {
	return fmt.Sprintf("%s/stays/%d", Base(r), id)
}

func SettingsURL(r *web.Request, tab string) string {
	return Base(r) + "/settings/transportation/" + tab
}

func ModeOptions(modes []models.TransportMode) []models.EnumOption {
	options := make([]models.EnumOption, 0, len(modes))
	for _, mode := range modes {
		options = append(options, models.EnumOption{Value: string(mode), Label: mode.Label()})
	}
	return options
}

func Directions(mode models.TransportMode) []models.EnumOption {
	return []models.EnumOption{
		{Value: string(models.DirectionIn), Label: models.DirectionIn.Label(mode)},
		{Value: string(models.DirectionOut), Label: models.DirectionOut.Label(mode)},
	}
}
