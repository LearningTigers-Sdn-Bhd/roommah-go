package bookingapi

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/netip"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/models"
)

type HoldInput struct {
	QuoteInput
	Guest   booking.BookingGuest `json:"guest"`
	Version string               `json:"quote_version"`
}

func (f *HoldInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Guest.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Guest.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.Guest.Phone, rule.Required, rule.Max(40)),
		rule.Field(&f.Guest.Nationality, rule.Required),
		rule.Field(&f.Guest.Requests, rule.Max(1000)),
		rule.Field(&f.Version, rule.Required, rule.Max(64)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[HoldInput]()
	if err != nil {
		return web.Fail(err)
	}
	form.Guest.Nationality = strings.ToUpper(strings.TrimSpace(form.Guest.Nationality))
	form.Nationality = form.Guest.Nationality
	if !countryCode(form.Nationality) {
		return apiError(http.StatusUnprocessableEntity, "invalid_fields", "Enter the lead guest's two-letter nationality code.")
	}
	search, err := form.search()
	if err != nil {
		return apiError(http.StatusUnprocessableEntity, "invalid_fields", err.Error())
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(key) > 120 {
		return apiError(http.StatusUnprocessableEntity, "invalid_fields", "Use an idempotency key of up to 120 characters.")
	}
	s := scope(r)
	var keyScope string
	if key != "" {
		if s.ClientID == nil {
			keyScope = fmt.Sprintf("%d:guest:%s:%s", s.Property.ID, r.IP(), key)
		} else {
			keyScope = fmt.Sprintf("%d:client:%d:%s", s.Property.ID, *s.ClientID, key)
		}
	}
	token := booking.BookingHoldToken(r, keyScope)
	hold, err := booking.CreateBookingHold(r, &s.Property, booking.CreateBookingHoldInput{
		BookingSearch: search, Lines: form.Lines, Guest: form.Guest, UnitTypeID: form.UnitTypeID, RatePlanID: form.RatePlanID, Version: form.Version,
		IP: guestIP(r, s.ClientID), Token: token, ClientID: s.ClientID, Replay: keyScope != "",
	})
	if err != nil {
		return bookingError(err)
	}
	return web.JSON(map[string]any{"token": token, "hold": booking.ReadBookingHold(r, hold)}).WithStatus(http.StatusCreated).WithHeader("Cache-Control", "no-store")
}

// guestIP counts open holds per guest. A browser call already comes from the guest.
// A server-to-server call (no Origin) comes from the client's server, so the guest's
// address comes from X-Guest-IP; the property-wide limit still caps a client that lies.
func guestIP(r *web.Request, clientID *int64) string {
	if clientID != nil && r.Header.Get("Origin") == "" {
		if addr, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Guest-IP"))); err == nil {
			return addr.String()
		}
	}
	return r.IP()
}

func findHold(r *web.Request) (models.BookingHold, error) {
	s := scope(r)
	hold, err := booking.FindBookingHold(r, s.Property.ID, s.ClientID, r.PathValue("hold"))
	if err != nil {
		return hold, err
	}
	quote := currentQuote(r)
	if quote.ID == 0 && hold.ConciergeQuoteID == nil ||
		quote.ID != 0 && hold.ConciergeQuoteID != nil && *hold.ConciergeQuoteID == quote.ID &&
			booking.OwnsConciergeHold(hold, r.CookieValue(conciergeBrowserCookie(quote))) {
		return hold, nil
	}
	return models.BookingHold{}, sql.ErrNoRows
}

func Show(r *web.Request) *web.Response {
	hold, err := findHold(r)
	if err != nil {
		return bookingError(err)
	}
	return holdResponse(r, hold)
}

func Destroy(r *web.Request) *web.Response {
	hold, err := findHold(r)
	if err == nil {
		err = booking.ReleaseBookingHold(r, hold)
	}
	if err != nil {
		return bookingError(err)
	}
	return web.NoContent()
}

func holdResponse(r *web.Request, hold models.BookingHold) *web.Response {
	out := map[string]any{"hold": booking.ReadBookingHold(r, hold)}
	if hold.Status == models.BookingConfirmed {
		if hold.ConciergeQuoteID != nil {
			out["message"] = booking.ErrConciergeQuoteBooked.Error()
		} else {
			s := scope(r)
			link, err := booking.BookingManageURL(r, &s.Property, hold.ID)
			if err != nil {
				return web.Fail(err)
			}
			out["manage_url"] = link
		}
	}
	return web.JSON(out).WithHeader("Cache-Control", "no-store")
}
