package conciergewalkins

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/kiosk"
	"app/actions/ledger"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	p, failure := walkInProperty(r)
	if failure != nil {
		return failure
	}
	search, failure := searchInput(r, p)
	if failure != nil {
		return failure
	}
	rows, err := kiosk.ConciergeWalkInOffers(r, p, search)
	if err != nil && !errors.Is(err, kiosk.ErrConciergeWalkInSearch) && !errors.Is(err, ledger.ErrDayUseAuditPending) {
		return web.Fail(err)
	}
	dayUse, dayUseErr := kiosk.ConciergeDayUseEnabled(r, p.ID)
	if dayUseErr != nil {
		return web.Fail(dayUseErr)
	}
	props := walkInProps(p, search)
	props["offers"], props["dayUseAvailable"] = rows, dayUse
	if err != nil {
		props["message"] = err.Error()
	}
	return inertia.Render("Guest/WalkIn", props)
}

func Create(r *web.Request) *web.Response {
	p, failure := walkInProperty(r)
	if failure != nil {
		return failure
	}
	search, failure := searchInput(r, p)
	if failure != nil {
		return failure
	}
	if search.RoomTypeID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	exists, err := model.Query[models.UnitType]().WhereEq("id", search.RoomTypeID).WhereEq("property_id", p.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Abort(http.StatusNotFound)
	}
	offers, err := kiosk.ConciergeWalkInOffers(r, p, search)
	if err != nil && !errors.Is(err, kiosk.ErrConciergeWalkInSearch) && !errors.Is(err, ledger.ErrDayUseAuditPending) {
		return web.Fail(err)
	}
	if len(offers) == 0 {
		return web.Redirect(walkInURL(p, search))
	}
	props := walkInProps(p, search)
	props["offer"], props["bookingKey"] = offers[0], core.RandomHexToken(32)
	return inertia.Render("Guest/WalkInDetails", props).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer")
}

func searchInput(r *web.Request, p *models.Property) (kiosk.ConciergeWalkInSearch, *web.Response) {
	search, err := r.Query[kiosk.ConciergeWalkInSearch]()
	if err != nil {
		return search, web.Abort(http.StatusBadRequest)
	}
	if search.Adults == 0 {
		search.Adults = 2
	}
	if search.Nights == 0 {
		search.Nights = 1
	}
	if search.DayUse {
		if search.Hours == 0 {
			search.Hours = 2
		}
		if search.Start == "" {
			search.Start = kiosk.ConciergeDayUseStart(r, p.ID)
		}
	}
	return search, nil
}

func walkInProperty(r *web.Request) (*models.Property, *web.Response) {
	p, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(r.PathValue("code"))).First(r)
	if db.IsNotFound(err) || (err == nil && p.Status != models.PropertyLive) {
		return nil, web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return nil, web.Fail(err)
	}
	settings, err := guestapp.LoadConciergeSettings(r, &p)
	if err != nil {
		return nil, web.Fail(err)
	}
	if !settings.WalkInEnabled {
		return nil, web.Abort(http.StatusNotFound)
	}
	return &p, nil
}

func walkInProps(p *models.Property, search kiosk.ConciergeWalkInSearch) inertia.Props {
	return inertia.Props{
		"property": p.Name, "currency": p.Currency, "arrival": p.BusinessDate,
		"search": search, "lobbyUrl": "/stay/" + p.Code, "bookUrl": "/stay/" + p.Code + "/walk-in",
		"searchUrl": walkInURL(p, search),
	}
}

func walkInURL(p *models.Property, search kiosk.ConciergeWalkInSearch) string {
	q := url.Values{"nights": {fmt.Sprint(search.Nights)}, "adults": {fmt.Sprint(search.Adults)}}
	if search.DayUse {
		q.Set("day_use", "true")
		q.Set("start_time", search.Start)
		q.Set("hours", fmt.Sprint(search.Hours))
	}
	return "/stay/" + p.Code + "/walk-in?" + q.Encode()
}
