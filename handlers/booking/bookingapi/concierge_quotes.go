package bookingapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/booking"
	"app/models"
)

type conciergeQuoteKey struct{}

type ConciergeQuoteAccess struct{}

func (ConciergeQuoteAccess) Handle(r *web.Request, next web.Next) *web.Response {
	prop, err := FindProperty(r, r.PathValue("code"))
	if err != nil {
		return bookingError(err)
	}
	if prop.Status != models.PropertyLive {
		return bookingError(booking.ErrBookingOffline)
	}
	on, err := aiassistant.IsOn(r, &prop, models.AIScopeUnitQuotes)
	if err != nil {
		return web.Fail(err)
	}
	if !on {
		return apiError(http.StatusNotFound, "quote_not_found", "This quote link is unavailable. Ask your host for a new quote.")
	}
	quote, err := booking.FindConciergeQuote(r, prop.ID, r.PathValue("quote"))
	if db.IsNotFound(err) {
		return apiError(http.StatusNotFound, "quote_not_found", "This quote link is invalid. Ask for a new quote in the chat.")
	}
	if err != nil {
		return web.Fail(err)
	}
	ctx := context.WithValue(r, accessKey{}, bookingAccess{Property: prop})
	ctx = context.WithValue(ctx, conciergeQuoteKey{}, quote)
	return next(r.WithContext(ctx)).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer").
		WithHeader("X-Robots-Tag", "noindex")
}

func ShowConciergeQuote(r *web.Request) *web.Response {
	s := scope(r)
	quote := currentQuote(r)
	checkout, err := booking.CurrentConciergeCheckout(r, quote, r.CookieValue(conciergeBrowserCookie(quote)))
	if errors.Is(err, booking.ErrConciergeQuoteBooked) || errors.Is(err, booking.ErrConciergeQuoteInCheckout) {
		return inertia.Render("Guest/ConciergeQuote", inertia.Props{
			"property": s.Property.Name, "lobby": "/stay/" + s.Property.Code, "message": err.Error(),
		})
	}
	if err != nil {
		return web.Fail(err)
	}
	return renderConciergeQuote(r, &s.Property, quote, checkout)
}

func renderConciergeQuote(r *web.Request, prop *models.Property, quote models.ConciergeQuote, checkout booking.ConciergeCheckout) *web.Response {
	props := inertia.Props{"property": prop.Name, "lobby": "/stay/" + prop.Code}
	var price booking.BookingQuote
	var search booking.BookingSearch
	var err error
	if checkout.Hold.ID != 0 {
		price, search, err = booking.PriceHeldConciergeQuote(r, prop, quote, checkout.Hold)
	} else {
		price, search, err = booking.ConciergeQuotePrice(r, prop, quote)
	}
	if err != nil {
		if !errors.Is(err, booking.ErrConciergeQuoteExpired) && !booking.IsBookingOfferUnavailable(err) && !errors.Is(err, booking.ErrBookingDates) {
			return web.Fail(err)
		}
		props["message"] = "This unit or rate is no longer available. Ask for a new quote in the chat."
		if errors.Is(err, booking.ErrConciergeQuoteExpired) {
			props["message"] = err.Error()
		}
		return inertia.Render("Guest/ConciergeQuote", props).WithStatus(http.StatusGone)
	}
	settings, err := booking.ConciergeBookingSettings(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	props["testMode"] = settings.PaymentMode == models.GatewayTest
	props["quote"], props["arrival"], props["departure"] = price, search.Arrival, search.Departure
	props["adults"], props["children"], props["quotedTotal"] = search.Adults, search.Children, quote.QuotedTotal
	props["api"] = "/api/concierge/" + prop.Code + "/quotes/" + quote.Token
	if checkout.Hold.ID != 0 {
		props["checkout"] = map[string]any{"token": checkout.Token, "hold": booking.ReadBookingHold(r, checkout.Hold)}
	}
	return inertia.Render("Guest/ConciergeQuote", props)
}

func StoreConciergeHold(r *web.Request) *web.Response {
	form, err := r.Validate[HoldInput]()
	if err != nil {
		return web.Fail(err)
	}
	form.Guest.Nationality = strings.ToUpper(strings.TrimSpace(form.Guest.Nationality))
	if !countryCode(form.Guest.Nationality) {
		return apiError(http.StatusUnprocessableEntity, "invalid_fields", "Enter the lead guest's two-letter nationality code.")
	}
	s := scope(r)
	quote := currentQuote(r)
	name := conciergeBrowserCookie(quote)
	checkout, err := booking.HoldConciergeQuote(r, &s.Property, quote, form.Guest, form.Version, r.IP(), r.CookieValue(name))
	switch {
	case errors.Is(err, booking.ErrConciergeQuoteExpired):
		return apiError(http.StatusGone, "quote_expired", err.Error())
	case errors.Is(err, booking.ErrConciergeQuoteInCheckout):
		return apiError(http.StatusConflict, "quote_in_checkout", err.Error())
	case errors.Is(err, booking.ErrConciergeQuoteBooked):
		return apiError(http.StatusConflict, "quote_booked", err.Error())
	case err != nil:
		return bookingError(err)
	}
	res := web.JSON(map[string]any{"token": checkout.Token, "hold": booking.ReadBookingHold(r, checkout.Hold)}).WithStatus(http.StatusCreated)
	if checkout.BrowserSecret != "" {
		browser := cookie.New(name, checkout.BrowserSecret, 24*time.Hour)
		browser.Path = "/"
		browser.Secure = true
		browser.SameSite = http.SameSiteLaxMode
		res.WithCookie(browser)
	}
	return res
}

func conciergeBrowserCookie(quote models.ConciergeQuote) string {
	return fmt.Sprintf("concierge_checkout_%d", quote.ID)
}

func currentQuote(r *web.Request) models.ConciergeQuote {
	quote, _ := r.Value(conciergeQuoteKey{}).(models.ConciergeQuote)
	return quote
}
