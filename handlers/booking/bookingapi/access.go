package bookingapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/actions/inventory"
	"app/models"
)

type accessKey struct{}

type bookingAccess struct {
	Property models.Property
	Settings models.BookingWebsiteSetting
	ClientID *int64
}

type Access struct {
	Limit  int
	Bucket string
}

func (m Access) Handle(r *web.Request, next web.Next) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	coarse := middleware.ThrottlePerMinute(240).WithBucket("booking-ingress").WithKey(code + ":" + r.IP())
	return coarse.Handle(r, func(r *web.Request) *web.Response {
		prop, err := FindProperty(r, code)
		if err != nil {
			return bookingError(err)
		}
		settings, err := booking.OnlineBookingWebsite(r, &prop)
		if err != nil {
			return bookingError(err)
		}
		s := bookingAccess{Property: prop, Settings: settings}
		if settings.Mode == models.BookingAPIOnly {
			return m.clientAccess(r, next, s)
		}
		r = r.WithContext(context.WithValue(r, accessKey{}, s))
		return middleware.ThrottlePerMinute(m.Limit).WithBucket(m.Bucket).WithKey(code+":"+r.IP()).Handle(r, next)
	})
}

func (m Access) clientAccess(r *web.Request, next web.Next, s bookingAccess) *web.Response {
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return bookingError(booking.ErrBookingClientUnauthorized)
	}
	client, err := booking.AuthenticateBookingClient(r, s.Property.ID, strings.TrimSpace(token))
	if err != nil {
		return bookingError(err)
	}
	origin := r.Header.Get("Origin")
	if origin != "" {
		allowed, err := booking.BookingOriginAllowed(r, client.ID, origin)
		if err != nil {
			return web.Fail(err)
		}
		if !allowed {
			return apiError(http.StatusForbidden, "origin_not_allowed", "This origin is not allowed for the booking client.")
		}
	}
	key := fmt.Sprintf("%s:%d", s.Property.Code, client.ID)
	s.ClientID = &client.ID
	r = r.WithContext(context.WithValue(r, accessKey{}, s))
	response := middleware.ThrottlePerMinute(120).WithBucket("booking-client").WithKey(key).Handle(r, func(r *web.Request) *web.Response {
		return middleware.ThrottlePerMinute(m.Limit).WithBucket(m.Bucket).WithKey(key).Handle(r, func(r *web.Request) *web.Response {
			if err := booking.TouchBookingClient(r, client); err != nil {
				return bookingError(err)
			}
			return next(r)
		})
	})
	return withBookingOrigin(response, origin)
}

func Preflight(r *web.Request) *web.Response {
	prop, err := FindProperty(r, r.PathValue("code"))
	if err != nil {
		return bookingError(err)
	}
	settings, err := booking.OnlineBookingWebsite(r, &prop)
	if err != nil {
		return bookingError(err)
	}
	if settings.Mode != models.BookingAPIOnly {
		return web.Abort(http.StatusForbidden)
	}
	client, err := booking.LoadBookingClient(r, prop.ID)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}
	origin := r.Header.Get("Origin")
	allowed, err := booking.BookingOriginAllowed(r, client.ID, origin)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}
	return withBookingOrigin(web.NoContent(), origin).
		WithHeader("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS").
		WithHeader("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key, X-Chat-Thread")
}

func withBookingOrigin(response *web.Response, origin string) *web.Response {
	if origin != "" {
		return response.WithHeader("Access-Control-Allow-Origin", origin).WithHeader("Vary", "Origin")
	}
	return response
}

func FindProperty(ctx context.Context, code string) (models.Property, error) {
	prop, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(code)).First(ctx)
	if db.IsNotFound(err) {
		return models.Property{}, booking.ErrBookingOffline
	}
	return prop, err
}

func scope(r *web.Request) bookingAccess {
	return r.Value(accessKey{}).(bookingAccess)
}

func apiError(status int, code, message string) *web.Response {
	return web.JSON(map[string]any{"error": map[string]string{"code": code, "message": message}}).WithStatus(status)
}

func bookingError(err error) *web.Response {
	var changed *booking.BookingPriceChanged
	switch {
	case errors.As(err, &changed):
		return web.JSON(map[string]any{"error": map[string]any{
			"code": "price_changed", "message": changed.Error(), "current_total": changed.Quote.Total, "quote": changed.Quote,
		}}).WithStatus(http.StatusConflict)
	case errors.Is(err, booking.ErrBookingClientUnauthorized):
		return apiError(http.StatusUnauthorized, "unauthorized", err.Error())
	case errors.Is(err, booking.ErrBookingOffline):
		return apiError(http.StatusNotFound, "property_not_found", err.Error())
	case db.IsNotFound(err):
		return apiError(http.StatusNotFound, "hold_not_found", "This hold could not be found. Search again for your dates.")
	case errors.Is(err, booking.ErrBookingDates):
		return apiError(http.StatusUnprocessableEntity, "outside_window", err.Error())
	case errors.Is(err, booking.ErrBookingHoldOpen):
		return apiError(http.StatusConflict, "hold_not_open", err.Error())
	case errors.Is(err, booking.ErrBookingHoldLimit):
		return apiError(http.StatusTooManyRequests, "hold_limit_reached", err.Error())
	case errors.Is(err, inventory.ErrNoAvailability), errors.Is(err, inventory.ErrUnitNotAvailable):
		return apiError(http.StatusConflict, "not_available", "This unit is no longer available for those dates. Search for another unit.")
	case errors.Is(err, booking.ErrBookingBasket):
		return apiError(http.StatusUnprocessableEntity, "invalid_basket", err.Error())
	case errors.Is(err, booking.ErrBookingParty):
		return apiError(http.StatusUnprocessableEntity, "party_does_not_fit", err.Error())
	case booking.IsBookingOfferUnavailable(err):
		return apiError(http.StatusUnprocessableEntity, "rate_unavailable", "This rate is unavailable for your dates or party. Choose another offer.")
	default:
		return web.Fail(err)
	}
}
