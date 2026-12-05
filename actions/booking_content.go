package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func LoadBookingContent(ctx context.Context, propertyID int64, public bool) ([]models.BookingContent, error) {
	query := model.Query[models.BookingContent]().WhereEq("property_id", propertyID)
	if public {
		query = query.WhereEq("active", true)
	}
	rows, err := query.OrderBy("kind").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	if public {
		registry, err := publicRegistryContent(ctx, propertyID)
		if err != nil {
			return nil, err
		}
		rows = append(rows, registry...)
	}
	for i := range rows {
		if !SafeBookingURL(rows[i].URL) {
			rows[i].URL = ""
		}
	}
	return rows, err
}

func SaveBookingHero(ctx context.Context, prop *models.Property, actor *models.User, data []byte, mime string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := UpdateBookingWebsite(ctx, prop, actor, "booking-website.hero-updated", func(_ context.Context, s *models.BookingWebsiteSetting) error {
			s.HeroURL = ""
			return nil
		}); err != nil {
			return err
		}
		_, err := db.Exec(ctx, "update booking_website_settings set hero_image = ?, hero_image_mime = ? where property_id = ?", data, mime, prop.ID)
		return err
	})
}

func BookingHeroURL(prop *models.Property, settings models.BookingWebsiteSetting) string {
	if SafeBookingURL(settings.HeroURL) {
		return settings.HeroURL
	}
	if settings.HeroImageMIME != "" {
		return "/book/" + prop.Code + "/image"
	}
	return ""
}
