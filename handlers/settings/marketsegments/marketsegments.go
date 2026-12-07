package marketsegments

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type segmentForm struct {
	Name   string `json:"name"`
	Active *bool  `json:"active"`
}

func (f *segmentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(50)))
}

type segmentRow struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	InUse  bool   `json:"in_use"`
}

func Index(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	segments, err := db.Select[segmentRow](r, `select m.id, m.name, m.active, exists (
		select from stays s where s.property_id = m.property_id and s.market_segment_id = m.id) in_use
		from market_segments m where m.property_id = ? and m.archived_at is null order by m.active desc, lower(m.name), m.id`, property.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/MarketSegments", inertia.Props{"segments": segments, "url": "/p/" + property.Code + "/settings/market-segments"})
}

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("segment")
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	return save(r, id)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("segment")
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	property := guards.CurrentProperty(r)
	if err := ledger.ArchiveMarketSegment(r, property.ID, id, models.CurrentUser(r)); err != nil {
		return segmentError(err)
	}
	return web.Redirect("/p/" + property.Code + "/settings/market-segments")
}

func save(r *web.Request, id int64) *web.Response {
	property := guards.CurrentProperty(r)
	form, err := r.Validate[segmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ledger.SaveMarketSegment(r, property.ID, id, models.CurrentUser(r), form.Name, form.Active == nil || *form.Active); err != nil {
		return segmentError(err)
	}
	return web.Redirect("/p/" + property.Code + "/settings/market-segments")
}

func segmentError(err error) *web.Response {
	if errors.Is(err, ledger.ErrMarketSegmentName) || errors.Is(err, ledger.ErrMarketSegmentInUse) {
		return web.Invalid("name", err.Error())
	}
	return web.Fail(err)
}
