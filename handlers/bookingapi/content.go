package bookingapi

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Content(r *web.Request) *web.Response {
	s := scope(r)
	content, err := actions.LoadBookingContent(r, s.Property.ID, true)
	if err != nil {
		return web.Fail(err)
	}
	title := s.Settings.Title
	if title == "" {
		title = s.Property.Name
	}
	galleries, err := actions.PublicBookingGalleries(r, &s.Property)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"title": title, "description": s.Settings.Description, "city": s.Property.City,
		"currency": s.Property.Currency, "hero": actions.BookingHeroURL(&s.Property, s.Settings),
		"content": content, "unit_galleries": galleries, "test_mode": s.Settings.PaymentMode == models.GatewayTest,
	})
}
