package booking

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/features"
	"app/models"
)

var (
	ErrBookingClientMode         = errors.New("Ask your administrator to enable API-only mode before creating a booking token.")
	ErrBookingClientOrigin       = errors.New("Enter up to ten HTTPS origins, one per line, without a path or trailing slash.")
	ErrBookingClientUnauthorized = errors.New("Use an active booking token for this property.")
)

func LoadBookingClient(ctx context.Context, propertyID int64) (models.BookingClient, error) {
	return model.Query[models.BookingClient]().WhereEq("property_id", propertyID).WhereNull("revoked_at").First(ctx)
}

func BookingClientOrigins(ctx context.Context, clientID int64) ([]string, error) {
	return db.Select[string](ctx, "select origin from booking_client_origins where client_id = ? order by origin", clientID)
}

func CreateBookingClient(ctx context.Context, prop *models.Property, actor *models.User, rawOrigins string) (string, error) {
	origins, err := parseBookingOrigins(rawOrigins)
	if err != nil {
		return "", err
	}
	token := "rm_book_" + core.RandomHexToken(32)
	return db.TransactionValue(ctx, func(ctx context.Context) (string, error) {
		if _, err := db.SelectOne[int64](ctx, "select id from properties where id = ? for update", prop.ID); err != nil {
			return "", err
		}
		settings, err := LoadBookingWebsite(ctx, prop.ID)
		if err != nil {
			return "", err
		}
		if settings.Mode != models.BookingAPIOnly {
			return "", ErrBookingClientMode
		}
		if err := RevokeBookingClient(ctx, prop, actor); err != nil {
			return "", err
		}
		client := models.BookingClient{PropertyID: prop.ID, TokenDigest: bookingDigest(token)}
		if err := model.Create(ctx, &client); err != nil {
			return "", err
		}
		for _, origin := range origins {
			if _, err := db.Exec(ctx, "insert into booking_client_origins (client_id, origin) values (?, ?)", client.ID, origin); err != nil {
				return "", err
			}
		}
		return token, core.LogActivity(ctx, &prop.ID, actor, "booking-website.client-created", "booking_client", client.ID, map[string]any{"origins": origins})
	})
}

func RevokeBookingClient(ctx context.Context, prop *models.Property, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, "select id from properties where id = ? for update", prop.ID); err != nil {
			return err
		}
		client, err := LoadBookingClient(ctx, prop.ID)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		client.RevokedAt = new(date.Now(ctx))
		if err := model.Save(ctx, &client); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "booking-website.client-revoked", "booking_client", client.ID, nil)
	})
}

func SwitchBookingWebsiteMode(ctx context.Context, prop *models.Property, actor *models.User, mode models.BookingWebsiteMode) error {
	active, err := feature.For(prop).Active(ctx, features.BookingEngine)
	if err != nil {
		return err
	}
	if !active {
		return ErrBookingOffline
	}
	return UpdateBookingWebsite(ctx, prop, actor, "booking-website.mode-changed", func(ctx context.Context, s *models.BookingWebsiteSetting) error {
		if s.Mode == mode {
			return nil
		}
		s.Mode, s.Published = mode, false
		if mode != models.BookingAPIOnly {
			return RevokeBookingClient(ctx, prop, actor)
		}
		return nil
	})
}

func AuthenticateBookingClient(ctx context.Context, propertyID int64, token string) (models.BookingClient, error) {
	if len(token) != 72 || !strings.HasPrefix(token, "rm_book_") {
		return models.BookingClient{}, ErrBookingClientUnauthorized
	}
	client, err := model.Query[models.BookingClient]().WhereEq("property_id", propertyID).
		WhereEq("token_digest", bookingDigest(token)).WhereNull("revoked_at").First(ctx)
	if db.IsNotFound(err) {
		return client, ErrBookingClientUnauthorized
	}
	return client, err
}

func TouchBookingClient(ctx context.Context, client models.BookingClient) error {
	res, err := db.Exec(ctx, "update booking_clients set last_used_at = ? where id = ? and property_id = ? and revoked_at is null", date.Now(ctx), client.ID, client.PropertyID)
	if err != nil {
		return err
	}
	if count, err := res.RowsAffected(); err != nil || count == 0 {
		if err != nil {
			return err
		}
		return ErrBookingClientUnauthorized
	}
	return nil
}

func BookingOriginAllowed(ctx context.Context, clientID int64, origin string) (bool, error) {
	return db.SelectOne[bool](ctx, "select exists(select 1 from booking_client_origins where client_id = ? and origin = ?)", clientID, origin)
}

func parseBookingOrigins(raw string) ([]string, error) {
	var origins []string
	seen := make(map[string]bool)
	for _, line := range strings.Split(raw, "\n") {
		origin := strings.TrimSpace(line)
		if origin == "" || seen[origin] {
			continue
		}
		parsed, err := url.Parse(origin)
		if err != nil || !SafeBookingURL(origin) || origin != "https://"+parsed.Host ||
			strings.Contains(parsed.Host, "*") || len(origins) == 10 {
			return nil, ErrBookingClientOrigin
		}
		seen[origin] = true
		origins = append(origins, origin)
	}
	return origins, nil
}
