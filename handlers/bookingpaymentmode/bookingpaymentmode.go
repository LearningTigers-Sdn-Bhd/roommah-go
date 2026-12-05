package bookingpaymentmode

import (
	"context"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type PaymentMode struct {
	Mode models.GatewayMode `json:"payment_mode"`
}

func (f *PaymentMode) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Mode, rule.Required, rule.In(string(models.GatewayTest), string(models.GatewayLive))))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[PaymentMode]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	err = actions.UpdateBookingWebsite(r, prop, models.CurrentUser(r), "booking-website.payment-mode-updated", func(_ context.Context, s *models.BookingWebsiteSetting) error {
		s.PaymentMode = form.Mode
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Booking payment mode updated.")
	return web.Back()
}
