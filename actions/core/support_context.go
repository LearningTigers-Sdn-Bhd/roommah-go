package core

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type supportSessionContextKey struct{}

func WithSupportSession(ctx context.Context, session *models.SupportSession) context.Context {
	return context.WithValue(ctx, supportSessionContextKey{}, session)
}

func CurrentSupportSession(ctx context.Context) *models.SupportSession {
	session, _ := ctx.Value(supportSessionContextKey{}).(*models.SupportSession)
	return session
}

func RequireSupportMoneyCorrection(ctx context.Context, propertyID int64) error {
	session := CurrentSupportSession(ctx)
	if session == nil {
		return nil
	}
	ok, err := db.SelectOne[bool](ctx, `
		select coalesce(ps.allow_support_money_corrections,true) and s.ended_at is null and s.expires_at > ?
		from support_sessions s left join property_settings ps on ps.property_id=s.property_id
		where s.id=? and s.property_id=? for update of s
	`, date.Now(ctx), session.ID, propertyID)
	if err != nil {
		return err
	}
	if !ok {
		return &web.Error{Status: http.StatusForbidden, Message: "This support session has ended or refunds and voids are blocked by the owner."}
	}
	return nil
}

func ActivePropertyOwners(ctx context.Context, propertyID int64) ([]models.User, error) {
	return db.Select[models.User](ctx, `
		select u.* from property_memberships m
		join users u on u.id=m.user_id
		join roles r on r.id=m.role_id and r.property_id=m.property_id
		where m.property_id=? and m.deactivated_at is null and u.deactivated_at is null
			and r.default_role='owner'
		order by u.id
	`, propertyID)
}
