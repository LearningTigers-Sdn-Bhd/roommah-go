package staymarketsegments

import (
	"errors"
	"fmt"

	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type segmentForm struct {
	ID *int64 `json:"market_segment_id"`
}

func Update(r *web.Request) *web.Response {
	property := guards.CurrentProperty(r)
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[segmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = ledger.SetStayMarketSegment(r, property.ID, stayID, models.CurrentUser(r), form.ID)
	if errors.Is(err, ledger.ErrMarketSegmentUnavailable) {
		return web.Invalid("market_segment_id", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/p/%s/stays/%d", property.Code, stayID))
}
