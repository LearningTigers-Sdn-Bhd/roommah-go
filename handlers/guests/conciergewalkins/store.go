package conciergewalkins

import (
	"encoding/hex"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"golang.org/x/text/language"

	"app/actions/core"
	"app/actions/inventory"
	"app/actions/kiosk"
	"app/actions/ledger"
)

type form struct {
	Search      kiosk.ConciergeWalkInSearch `json:"search"`
	Name        string                      `json:"name"`
	Email       string                      `json:"email"`
	Phone       string                      `json:"phone"`
	Nationality string                      `json:"nationality"`
	Key         string                      `json:"key"`
	Version     string                      `json:"version"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Max(40)),
		rule.Field(&f.Nationality, rule.Required, rule.Max(2)),
		rule.Field(&f.Key, rule.Required, rule.Max(64)),
		rule.Field(&f.Version, rule.Required, rule.Max(64)),
	)
}

func Store(r *web.Request) *web.Response {
	p, failure := walkInProperty(r)
	if failure != nil {
		return failure
	}
	f, err := r.Validate[form]()
	if err != nil {
		return web.Fail(err)
	}
	key, err := hex.DecodeString(f.Key)
	if err != nil || len(key) != 32 {
		return web.Invalid("booking", "This details form expired. Open the room offer again.")
	}
	region, err := language.ParseRegion(strings.ToUpper(f.Nationality))
	if err != nil || !region.IsCountry() || len(f.Nationality) != 2 {
		return web.Invalid("nationality", "Enter a two-letter nationality code, such as MY for Malaysia.")
	}
	nationality := region.String()
	stay, err := kiosk.BookConciergeWalkIn(r, p, f.Search, ledger.GuestInput{
		Name: f.Name, Email: &f.Email, Phone: &f.Phone, NationalityCode: &nationality,
	}, f.Key, f.Version)
	switch {
	case db.IsNotFound(err), errors.Is(err, kiosk.ErrConciergeWalkInDisabled):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, inventory.ErrNoAvailability), errors.Is(err, inventory.ErrDayUseTimes),
		errors.Is(err, kiosk.ErrConciergeWalkInGone), errors.Is(err, kiosk.ErrConciergeWalkInPrice),
		errors.Is(err, kiosk.ErrConciergeWalkInSearch), errors.Is(err, kiosk.ErrConciergeWalkInCapacity),
		errors.Is(err, ledger.ErrDayUseAuditPending):
		return web.Invalid("booking", err.Error())
	case errors.Is(err, ledger.ErrBusinessDateClosed), errors.Is(err, ledger.ErrBusinessDateAuditing):
		return web.Invalid("booking", "Walk-in booking will reopen after the property closes its business date. Try again shortly.")
	case err != nil:
		return web.Fail(err)
	}
	link, err := core.BuildGuestConciergeURL(r, p, stay.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(link).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer")
}
