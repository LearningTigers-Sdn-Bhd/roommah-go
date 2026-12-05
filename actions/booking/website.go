package booking

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/features"
	"app/models"
)

var ErrBookingOffline = errors.New("This property is not taking online bookings. Contact the property directly.")

func LoadBookingWebsite(ctx context.Context, propertyID int64) (models.BookingWebsiteSetting, error) {
	settings, err := db.SelectOne[models.BookingWebsiteSetting](ctx, `
		select id, property_id, mode, published, payment_mode, deposit_percent,
			cancellation_days, cancellation_percent, title, description, template,
			hero_url, hero_image_mime, seo_title, seo_description, created_at, updated_at
		from booking_website_settings where property_id = ?
	`, propertyID)
	if db.IsNotFound(err) {
		return models.BookingWebsiteSetting{
			PropertyID: propertyID, Mode: models.BookingMicrosite, PaymentMode: models.GatewayTest,
			DepositPercent: numeric.FromInt(100), Template: models.BookingClassic,
		}, nil
	}
	return settings, err
}

func OnlineBookingWebsite(ctx context.Context, prop *models.Property) (models.BookingWebsiteSetting, error) {
	if prop.Status != models.PropertyLive {
		return models.BookingWebsiteSetting{}, ErrBookingOffline
	}
	on, err := feature.For(prop).Active(ctx, features.BookingEngine)
	if err != nil {
		return models.BookingWebsiteSetting{}, err
	}
	if !on {
		return models.BookingWebsiteSetting{}, ErrBookingOffline
	}
	settings, err := LoadBookingWebsite(ctx, prop.ID)
	if err == nil && !settings.Published {
		err = ErrBookingOffline
	}
	return settings, err
}

func UpdateBookingWebsite(
	ctx context.Context, prop *models.Property, actor *models.User, event string,
	change func(context.Context, *models.BookingWebsiteSetting) error,
) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, "select id from properties where id = ? for update", prop.ID); err != nil {
			return err
		}
		settings, err := LoadBookingWebsite(ctx, prop.ID)
		if err != nil {
			return err
		}
		if err := change(ctx, &settings); err != nil {
			return err
		}
		if settings.ID == 0 {
			err = model.Create(ctx, &settings)
		} else {
			err = model.Save(ctx, &settings)
		}
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, event, "booking_website_setting", settings.ID, map[string]any{
			"mode": settings.Mode, "published": settings.Published, "payment_mode": settings.PaymentMode,
			"deposit_percent":   settings.DepositPercent.String(),
			"cancellation_days": settings.CancellationDays, "cancellation_percent": settings.CancellationPercent.String(),
			"template": settings.Template,
		})
	})
}

func SafeBookingURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && !strings.ContainsAny(raw, "\\\r\n\t") &&
		parsed.Scheme == "https" && parsed.Hostname() != "" && parsed.User == nil
}
