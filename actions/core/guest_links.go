package core

import (
	"context"
	"time"

	"go.laravel.com/urls"

	"app/models"
)

const GuestLinkLifetime = 7 * 24 * time.Hour

func BuildGuestPreCheckInURL(ctx context.Context, prop *models.Property, stayID int64) (string, error) {
	return urls.TemporarySignedRoute(ctx, "guest.pre-check-in.show", GuestLinkLifetime, "code", prop.Code, "stay", stayID)
}

func BuildGuestConciergeURL(ctx context.Context, prop *models.Property, stayID int64) (string, error) {
	return urls.TemporarySignedRoute(ctx, "guest.concierge.show", GuestLinkLifetime, "code", prop.Code, "stay", stayID)
}
