package bookingpublication

import (
	"context"
	"errors"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/features"
	appmiddleware "app/middleware"
	"app/models"
)

var (
	errPublishOffline = errors.New("Publish after the property goes live and an administrator enables online booking.")
	errConfirmTest    = errors.New("Confirm that guests will use test payments before publishing.")
)

type Publication struct {
	Published   bool `json:"published"`
	ConfirmTest bool `json:"confirm_test"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[Publication]()
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	err = actions.UpdateBookingWebsite(r, prop, models.CurrentUser(r), "booking-website.publication-updated", func(ctx context.Context, s *models.BookingWebsiteSetting) error {
		if form.Published {
			active, err := feature.For(prop).Active(ctx, features.BookingEngine)
			if err != nil {
				return err
			}
			if prop.Status != models.PropertyLive || !active {
				return errPublishOffline
			}
			if s.PaymentMode == models.GatewayTest && !form.ConfirmTest {
				return errConfirmTest
			}
		}
		s.Published = form.Published
		return nil
	})
	if errors.Is(err, errPublishOffline) {
		return web.Invalid("published", err.Error())
	}
	if errors.Is(err, errConfirmTest) {
		return web.Invalid("confirm_test", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Booking publication updated.")
	return web.Back()
}
