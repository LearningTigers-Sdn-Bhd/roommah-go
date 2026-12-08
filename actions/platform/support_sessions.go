package platform

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

const SupportSessionKey = "platform.support-session"

var ErrSupportAlreadyActive = errors.New("end your current support session before starting another")

type SupportStaff struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func SupportTargets(ctx context.Context, propertyID int64) ([]SupportStaff, error) {
	return db.Select[SupportStaff](ctx, `
		select u.id,u.name,u.email from users u join property_memberships m on m.user_id=u.id
		where m.property_id=? and m.deactivated_at is null and u.deactivated_at is null
			and not u.is_admin and not u.is_unit_owner and not u.is_company_user and not u.must_change_password
		order by u.name,u.id
	`, propertyID)
}

func SupportUser(ctx context.Context, propertyID, staffID int64) (models.User, error) {
	return db.SelectOne[models.User](ctx, `
		select u.* from users u join property_memberships m on m.user_id=u.id
		where m.property_id=? and u.id=? and m.deactivated_at is null and u.deactivated_at is null
			and not u.is_admin and not u.is_unit_owner and not u.is_company_user and not u.must_change_password
	`, propertyID, staffID)
}

func StartSupportSession(ctx context.Context, admin *models.User, prop *models.Property, staffID int64, reason string) (models.SupportSession, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.SupportSession, error) {
		if admin == nil || !admin.IsAdmin || !admin.IsActive() || prop.Status == models.PropertySuspended {
			return models.SupportSession{}, &db.NotFoundError{Table: "properties"}
		}
		if _, err := db.SelectOne[int64](ctx, "select id from users where id=? for update", admin.ID); err != nil {
			return models.SupportSession{}, err
		}
		if _, err := SupportUser(ctx, prop.ID, staffID); err != nil {
			return models.SupportSession{}, err
		}
		now := date.Now(ctx)
		active, err := db.SelectOne[bool](ctx, "select exists(select 1 from support_sessions where admin_id=? and ended_at is null and expires_at>?)", admin.ID, now)
		if err != nil {
			return models.SupportSession{}, err
		}
		if active {
			return models.SupportSession{}, ErrSupportAlreadyActive
		}
		if err := endExpiredSupportSessions(ctx, &admin.ID); err != nil {
			return models.SupportSession{}, err
		}
		session := models.SupportSession{AdminID: admin.ID, StaffID: staffID, PropertyID: prop.ID, Reason: reason,
			StartedAt: now, ExpiresAt: now.Add(30 * time.Minute)}
		if err := model.Create(ctx, &session); err != nil {
			return models.SupportSession{}, err
		}
		err = core.LogActivity(core.WithSupportSession(ctx, &session), &prop.ID, admin, "support.started", "support_session", session.ID, nil)
		return session, err
	})
}

func EndSupportSession(ctx context.Context, id, adminID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		session, err := db.SelectOne[models.SupportSession](ctx, "select * from support_sessions where id=? and admin_id=? for update", id, adminID)
		if err != nil || session.EndedAt != nil {
			return err
		}
		return endSupportSession(ctx, &session)
	})
}
