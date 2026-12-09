package bookingsite

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/actions/booking"
	"app/handlers/booking/bookingapi"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	prop, settings, err := hostedWebsite(r)
	if errors.Is(err, booking.ErrBookingOffline) {
		return inertia.Render("Booking/Unavailable", nil).WithStatus(http.StatusNotFound).
			WithHeader("X-Robots-Tag", "noindex")
	}
	if err != nil {
		return web.Fail(err)
	}
	title := settings.Title
	if title == "" {
		title = prop.Name
	}
	seo := settings.SEOTitle
	if seo == "" {
		seo = title + " | Book your stay"
	}
	description := settings.SEODescription
	if description == "" {
		description = settings.Description
	}
	hero := booking.BookingHeroURL(&prop, settings)
	meta := head.Head{Title: seo, Description: description, Type: "website"}
	if hero != "" {
		meta.Images = []head.Image{{URL: hero, Alt: title}}
	}
	head.Merge(r, meta)
	content, err := booking.LoadBookingContent(r, prop.ID, true)
	if err != nil {
		return web.Fail(err)
	}
	galleries, err := booking.PublicBookingGalleries(r, &prop)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"title": title, "description": settings.Description, "template": settings.Template,
		"hero": hero, "content": content, "unit_galleries": galleries, "location": prop.City,
		"api": "/api/booking/" + prop.Code, "testMode": settings.PaymentMode == models.GatewayTest,
	}
	on, err := aiassistant.IsOn(r, &prop, models.AIScopeBookingEngine)
	if err != nil {
		return web.Fail(err)
	}
	if on {
		props["chatUrl"] = "/api/booking/" + prop.Code + "/ai/messages"
		if prop.ContactEmail != nil {
			props["chatContact"] = "mailto:" + *prop.ContactEmail
		} else if prop.ContactPhone != nil {
			props["chatContact"] = "tel:" + *prop.ContactPhone
		}
	}
	return inertia.Render("Booking/Site", props).WithHeader("Referrer-Policy", "no-referrer")
}

func Image(r *web.Request) *web.Response {
	prop, err := bookingapi.FindProperty(r, r.PathValue("code"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	settings, err := booking.OnlineBookingWebsite(r, &prop)
	if errors.Is(err, booking.ErrBookingOffline) || (err == nil && settings.HeroImageMIME == "") {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	data, err := db.SelectOne[[]byte](r, "select hero_image from booking_website_settings where property_id = ?", prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(string(data)).WithHeader("Content-Type", settings.HeroImageMIME).
		WithHeader("X-Content-Type-Options", "nosniff").WithHeader("Cache-Control", "public, max-age=300")
}

func hostedWebsite(r *web.Request) (models.Property, models.BookingWebsiteSetting, error) {
	prop, err := bookingapi.FindProperty(r, r.PathValue("code"))
	if err != nil {
		return prop, models.BookingWebsiteSetting{}, err
	}
	settings, err := booking.OnlineBookingWebsite(r, &prop)
	if err == nil && settings.Mode != models.BookingMicrosite {
		err = booking.ErrBookingOffline
	}
	return prop, settings, err
}
