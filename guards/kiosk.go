package guards

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/features"
	"app/models"
)

const KioskKeyWindow = 30 * time.Minute

type kioskContextKey struct{}

type RequireKioskDevice struct{}

func (RequireKioskDevice) Handle(r *web.Request, next web.Next) *web.Response {
	token := CurrentAPIToken(r)
	if token == nil {
		return kioskUnauthorized()
	}
	kiosk, err := model.Query[models.Kiosk]().
		WhereEq("property_id", token.PropertyID).
		WhereEq("api_token_id", token.ID).
		WhereNull("revoked_at").
		First(r)
	if db.IsNotFound(err) {
		return kioskUnauthorized()
	}
	if err != nil {
		return web.Fail(err)
	}
	prop, err := model.Query[models.Property]().
		WhereEq("id", kiosk.PropertyID).
		Where("status", "<>", models.PropertySuspended).
		First(r)
	if db.IsNotFound(err) {
		return kioskUnauthorized()
	}
	if err != nil {
		return web.Fail(err)
	}
	active, err := feature.For(&prop).Active(r, features.Kiosks)
	if err != nil {
		return web.Fail(err)
	}
	if !active {
		return kioskUnauthorized()
	}
	touchKioskLastUsed(r, &kiosk)

	ctx := context.WithValue(r, kioskContextKey{}, &kiosk)
	ctx = context.WithValue(ctx, propertyContextKey{}, &prop)
	return next(r.WithContext(ctx)).WithHeader("Cache-Control", "no-store")
}

func CurrentKiosk(ctx context.Context) *models.Kiosk {
	k, _ := ctx.Value(kioskContextKey{}).(*models.Kiosk)
	return k
}

// RequireKioskCheckInReplayAccess blocks idempotent replays of POST /check-in once the 30-minute
// same-device window has elapsed or when another kiosk or staff checked the stay in.
type RequireKioskCheckInReplayAccess struct{}

func (RequireKioskCheckInReplayAccess) Handle(r *web.Request, next web.Next) *web.Response {
	kiosk := CurrentKiosk(r)
	prop := CurrentProperty(r)
	if kiosk == nil || prop == nil {
		return kioskUnauthorized()
	}
	stayID, err := r.PathInt("stay")
	if err != nil {
		return next(r)
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", stayID).First(r)
	if db.IsNotFound(err) {
		return next(r)
	}
	if err != nil {
		return web.Fail(err)
	}
	if stay.Status == models.StayCheckedIn && !kioskOwnsRecentCheckIn(stay, kiosk.ID, date.Now(r)) {
		if _, checkErr := rate.Check(r, KioskLookupLockoutKey(kiosk.ID), KioskLookupLimit()); checkErr != nil {
			return apiTokenRateError(checkErr)
		}
		_ = rate.Hit(r, KioskLookupLockoutKey(kiosk.ID), KioskLookupLimit())
		return apiAccessError(http.StatusNotFound, "booking_not_found", "We could not find that booking. Check your reference or ask our team for help.")
	}
	return next(r)
}

type KioskPairRateLimit struct{}

func (KioskPairRateLimit) Handle(r *web.Request, next web.Next) *web.Response {
	if _, err := rate.Attempt(r, "kiosk-pair:"+r.IP(), rate.PerMinute(20)); err != nil {
		return apiTokenRateError(err)
	}
	return next(r).WithHeader("Cache-Control", "no-store")
}

type KioskWalkInRateLimit struct{}

func (KioskWalkInRateLimit) Handle(r *web.Request, next web.Next) *web.Response {
	kiosk := CurrentKiosk(r)
	if kiosk == nil {
		return kioskUnauthorized()
	}
	if _, err := rate.Attempt(r, fmt.Sprintf("kiosk-walk-in:kiosk:%d", kiosk.ID), rate.PerMinute(20)); err != nil {
		return apiTokenRateError(err)
	}
	if _, err := rate.Attempt(r, "kiosk-walk-in:ip:"+r.IP(), rate.PerMinute(40)); err != nil {
		return apiTokenRateError(err)
	}
	return next(r)
}

func KioskLookupLockoutKey(kioskID int64) string {
	return fmt.Sprintf("kiosk-lookup-failures:%d", kioskID)
}

func KioskLookupLimit() rate.Limit {
	return rate.Per(10, 5*time.Minute)
}

func kioskOwnsRecentCheckIn(stay models.Stay, kioskID int64, now time.Time) bool {
	if stay.KioskCheckedInByID == nil || *stay.KioskCheckedInByID != kioskID || stay.KioskCheckedInAt == nil {
		return false
	}
	elapsed := now.Sub(*stay.KioskCheckedInAt)
	return elapsed >= 0 && elapsed <= KioskKeyWindow
}

func touchKioskLastUsed(ctx context.Context, kiosk *models.Kiosk) {
	now := date.Now(ctx)
	if kiosk.LastUsedAt != nil && now.Sub(*kiosk.LastUsedAt) < time.Minute {
		return
	}
	_, _ = db.Exec(ctx, "update kiosks set last_used_at = ?, updated_at = ? where id = ? and property_id = ?",
		now, now, kiosk.ID, kiosk.PropertyID)
	kiosk.LastUsedAt = &now
}

func kioskUnauthorized() *web.Response {
	return apiAccessError(http.StatusUnauthorized, "kiosk_unauthorized", "This kiosk is not authorized. Contact your property team.").
		WithHeader("WWW-Authenticate", "Bearer")
}
