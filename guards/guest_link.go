package guards

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

type guestStayContextKey struct{}

type GuestStayContext struct {
	Property  models.Property
	Stay      models.Stay
	ExpiresAt time.Time
}

type VerifyGuestStayLink struct {
	AllowCheckedOut bool
}

func (v VerifyGuestStayLink) Handle(r *web.Request, next web.Next) *web.Response {
	linkKind := "pre-check-in link"
	if v.AllowCheckedOut {
		linkKind = "stay link"
	}
	if err := urls.Verify(r, r.URL); err != nil {
		if errors.Is(err, urls.ErrExpired) {
			return renderGuestError(http.StatusForbidden, "Link expired",
				"This link expired. Ask your host for a new "+linkKind+".")
		}
		return renderGuestError(http.StatusForbidden, "Invalid link",
			"This link is not valid. Ask your host to send your "+linkKind+" again.")
	}

	expStr := r.URL.Query().Get("expires")
	expSec, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || expSec <= 0 {
		return renderGuestError(http.StatusForbidden, "Invalid link",
			"This link is missing its expiry time. Ask your host for a new "+linkKind+".")
	}

	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	stayID, err := r.PathInt("stay")
	if code == "" || err != nil {
		return renderGuestError(http.StatusNotFound, "Booking not found",
			"We could not find this booking. Check your link or ask your host for a new one.")
	}

	prop, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return renderGuestError(http.StatusNotFound, "Booking not found",
			"We could not find this booking. Check your link or ask your host for a new one.")
	}
	if err != nil {
		return web.Fail(err)
	}

	stay, err := model.Query[models.Stay]().
		WhereEq("id", stayID).WhereEq("property_id", prop.ID).
		With("guest", "unit", "unit_type").First(r)
	if db.IsNotFound(err) {
		return renderGuestError(http.StatusNotFound, "Booking not found",
			"We could not find this booking. Check your link or ask your host for a new one.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if prop.Status != models.PropertyLive {
		return renderGuestError(http.StatusForbidden, "Guest access is unavailable",
			"This property cannot accept guest check-ins right now. Contact your host for arrival instructions.")
	}
	if failure := v.stayStatusError(stay); failure != nil {
		return failure
	}

	ctx := context.WithValue(r, guestStayContextKey{}, &GuestStayContext{
		Property:  prop,
		Stay:      stay,
		ExpiresAt: time.Unix(expSec, 0),
	})
	return next(r.WithContext(ctx))
}

func (v VerifyGuestStayLink) stayStatusError(stay models.Stay) *web.Response {
	switch stay.Status {
	case models.StayCancelled, models.StayNoShow:
		if stay.ConciergeWalkInKey != nil && stay.KioskWalkInReleasedAt != nil {
			return renderGuestError(http.StatusGone, "Walk-in hold expired",
				"Your payment window ended and the unit was released. Return to the property guide to search again.")
		}
		return renderGuestError(http.StatusGone, "Booking inactive",
			"This booking is no longer active. Contact your host if you think this is a mistake.")
	case models.StayCheckedOut:
		if !v.AllowCheckedOut {
			return renderGuestError(http.StatusGone, "Stay ended",
				"This stay has already ended. Contact your host if you need a copy of your receipt.")
		}
	}

	return nil
}

func CurrentGuestStay(ctx context.Context) *GuestStayContext {
	v, _ := ctx.Value(guestStayContextKey{}).(*GuestStayContext)
	return v
}

func renderGuestError(status int, heading, message string) *web.Response {
	return inertia.Render("Guest/Error", inertia.Props{
		"heading": heading,
		"message": message,
	}).WithStatus(status)
}
