package kioskapi

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/actions/kiosk"
	"app/guards"
	"app/models"
)

func JSON(body any) *web.Response {
	return web.JSON(body).WithHeader("Cache-Control", "no-store")
}

func Error(status int, code, message string) *web.Response {
	return web.JSON(map[string]any{
		"error": map[string]string{"code": code, "message": message},
	}).WithStatus(status).WithHeader("Cache-Control", "no-store")
}

func CheckLookupLockout(r *web.Request) *web.Response {
	device := guards.CurrentKiosk(r)
	if device == nil {
		return Error(http.StatusUnauthorized, "kiosk_unauthorized", "This kiosk is not authorized. Contact your property team.").
			WithHeader("WWW-Authenticate", "Bearer")
	}
	if _, err := rate.Check(r, guards.KioskLookupLockoutKey(device.ID), guards.KioskLookupLimit()); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			seconds := max(int(math.Ceil(tooMany.RetryAfter.Seconds())), 1)
			return Error(http.StatusTooManyRequests, "rate_limited", "Too many lookup attempts. Wait a moment and try again.").
				WithHeader("Retry-After", strconv.Itoa(seconds))
		}
		return web.Fail(err)
	}
	return nil
}

func RecordLookupMiss(r *web.Request) {
	if device := guards.CurrentKiosk(r); device != nil {
		_ = rate.Hit(r, guards.KioskLookupLockoutKey(device.ID), guards.KioskLookupLimit())
	}
}

func LookupStay(r *web.Request, opts kiosk.StayLookupOptions) (models.Stay, *web.Response) {
	if blocked := CheckLookupLockout(r); blocked != nil {
		return models.Stay{}, blocked
	}
	stayID, err := r.PathInt("stay")
	if err != nil || stayID <= 0 {
		RecordLookupMiss(r)
		return models.Stay{}, Error(http.StatusNotFound, "booking_not_found", kiosk.ErrBookingNotFound.Error())
	}
	prop := guards.CurrentProperty(r)
	device := guards.CurrentKiosk(r)
	stay, err := kiosk.FindStayByID(r, prop, device, stayID, opts)
	if err != nil {
		RecordLookupMiss(r)
		return models.Stay{}, MapLookupError(err)
	}
	return stay, nil
}

func MapLookupError(err error) *web.Response {
	if refusal, ok := errors.AsType[*kiosk.RefusalError](err); ok {
		return Error(refusal.Status, refusal.Code, refusal.Message)
	}
	switch {
	case errors.Is(err, kiosk.ErrHoldExpired):
		return Error(http.StatusConflict, "hold_expired", kiosk.ErrHoldExpired.Error())
	case errors.Is(err, kiosk.ErrAmbiguousReference):
		return Error(http.StatusConflict, "server_error", kiosk.ErrAmbiguousReference.Error())
	case errors.Is(err, kiosk.ErrNotOpen):
		return Error(http.StatusConflict, "server_error", kiosk.ErrNotOpen.Error())
	case errors.Is(err, kiosk.ErrTermsNotReady):
		return Error(http.StatusConflict, "server_error", kiosk.ErrTermsNotReady.Error())
	case errors.Is(err, kiosk.ErrBookingNotFound):
		return Error(http.StatusNotFound, "booking_not_found", kiosk.ErrBookingNotFound.Error())
	default:
		return web.Fail(err)
	}
}
