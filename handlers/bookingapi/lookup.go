package bookingapi

import (
	"net/http"
	"strings"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/booking"
)

type Lookup struct {
	ShortCode string `json:"short_code"`
	Email     string `json:"email"`
}

func (f *Lookup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShortCode, rule.Required, rule.Max(12)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
	)
}

func FindBooking(r *web.Request) *web.Response {
	form, err := r.Validate[Lookup]()
	if err != nil {
		return web.Fail(err)
	}
	code := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToUpper(r)
	}, form.ShortCode)
	email := strings.ToLower(strings.TrimSpace(form.Email))
	s := scope(r)
	hold, err := db.SelectOne[int64](r, `
		select h.id from booking_holds h
		join stays s on s.id = h.stay_id and s.property_id = h.property_id
		join guests g on g.id = s.guest_id and g.property_id = h.property_id
		where h.property_id = ? and h.status = 'confirmed' and h.client_id is not distinct from ?::bigint
			and s.short_code = ? and lower(trim(g.email)) = ? and g.anonymized_at is null
	`, s.Property.ID, s.ClientID, code, email)
	if db.IsNotFound(err) {
		return apiError(http.StatusNotFound, "booking_not_found", "Those details did not match a booking. Check the code and email in your confirmation.")
	}
	if err != nil {
		return web.Fail(err)
	}
	link, err := booking.BookingManageURL(r, &s.Property, hold)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"manage_url": link}).WithHeader("Cache-Control", "no-store")
}
