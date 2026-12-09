package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

type AuditExceptionAction string

const (
	AuditExceptionRetry   AuditExceptionAction = "retry"
	AuditExceptionReprice AuditExceptionAction = "reprice"
)

var (
	ErrAuditExceptionResolved = errors.New("This audit exception has already been resolved.")
	ErrAuditExceptionStay     = errors.New("Only checked-in or checked-out stays can post a missed night.")
)

type carriedAuditException struct {
	ID        int64
	StayID    *int64
	EventID   *int64
	Reference string
	GuestName string
	Type      string
	Message   string
	Date      date.Date
	Package   bool
}

func collectCarriedExceptions(ctx context.Context, prop *models.Property, d date.Date) ([]AuditReadinessItem, error) {
	rows, err := db.Select[carriedAuditException](ctx, `
		select ex.id, ex.stay_id, fb.event_id, coalesce(s.reference, '') reference, coalesce(g.name, '') guest_name,
			ex.type, ex.message, bd.date, coalesce(rp.pricing_basis = 'package' and rp.fixed_nights is distinct from 0, false) package
		from night_audit_exceptions ex
		join night_audits na on na.property_id = ex.property_id and na.id = ex.night_audit_id
		join business_dates bd on bd.property_id = na.property_id and bd.id = na.business_date_id
		left join facility_bookings fb on fb.property_id = ex.property_id and fb.id = ex.facility_booking_id
		left join stays s on s.property_id = ex.property_id and s.id = ex.stay_id
		left join guests g on g.id = s.guest_id
		left join rate_plans rp on rp.property_id = s.property_id and rp.id = s.rate_plan_id
		where ex.property_id = ? and ex.resolved_at is null and bd.date < ?
			and (ex.type not in ('overdue_departure', 'day_use_not_extended') or s.status = 'checked_in')
		order by bd.date, ex.id`, prop.ID, d)
	if err != nil {
		return nil, err
	}
	items := make([]AuditReadinessItem, 0, len(rows))
	for _, row := range rows {
		item := AuditReadinessItem{Check: "carried_exception", Label: "Left from an earlier audit", StayID: row.StayID,
			StayRef: row.Reference, GuestName: row.GuestName, Detail: row.Date.String() + " · " + auditExceptionAdvice(row.Message), ExceptionID: row.ID}
		if row.StayID != nil {
			item.StayURL = fmt.Sprintf("/p/%s/stays/%d", prop.Code, *row.StayID)
			if row.Type == "facility" {
				item.StayURL += "/facilities"
			}
		} else if row.EventID != nil {
			item.StayURL = fmt.Sprintf("/p/%s/events/%d", prop.Code, *row.EventID)
		}
		if row.Type == "room_charge" && row.StayID != nil {
			item.ExceptionAction = AuditExceptionRetry
			if row.Package && row.Message == inventory.ErrInclusionExceedsNightAmount.Error() {
				item.ExceptionAction = AuditExceptionReprice
			}
		}
		items = append(items, item)
	}
	return items, nil
}

func auditExceptionAdvice(message string) string {
	switch message {
	case inventory.ErrInclusionExceedsNightAmount.Error():
		return "The night's price is less than its inclusions, so it could not be split."
	case ErrFolioNotOpen.Error():
		return "The folio was closed, so the charge could not be posted."
	default:
		return message
	}
}

func lockAuditException(ctx context.Context, propertyID, exceptionID int64) (models.NightAuditException, error) {
	return db.SelectOne[models.NightAuditException](ctx, "select * from night_audit_exceptions where property_id = ? and id = ? for update", propertyID, exceptionID)
}

func lockPostableAuditStay(ctx context.Context, propertyID, stayID int64) (models.Stay, error) {
	stay, err := LockStay(ctx, propertyID, stayID)
	if err == nil && stay.Status != models.StayCheckedIn && stay.Status != models.StayCheckedOut {
		err = ErrAuditExceptionStay
	}
	return stay, err
}

func RetryAuditRoomCharge(ctx context.Context, prop *models.Property, actor *models.User, exceptionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockReadinessDate(ctx, prop); err != nil {
			return err
		}
		ex, err := lockAuditException(ctx, prop.ID, exceptionID)
		if err != nil {
			return err
		}
		if ex.Type != "room_charge" || ex.ResolvedAt != nil || ex.StayID == nil {
			return ErrExceptionNotRetried
		}
		stay, err := lockPostableAuditStay(ctx, prop.ID, *ex.StayID)
		if err != nil {
			return err
		}
		night, err := carriedExceptionDate(ctx, prop, ex.NightAuditID)
		if err != nil {
			return err
		}
		return retryAuditRoomChargeTx(ctx, prop, actor, stay, ex.ID, night)
	})
}

func carriedExceptionDate(ctx context.Context, prop *models.Property, auditID int64) (date.Date, error) {
	night, err := db.SelectOne[date.Date](ctx, `select bd.date from night_audits na
		join business_dates bd on bd.property_id = na.property_id and bd.id = na.business_date_id
		where na.property_id = ? and na.id = ? and bd.date < ?`, prop.ID, auditID, prop.BusinessDate)
	if db.IsNotFound(err) {
		return night, ErrExceptionNotRetried
	}
	return night, err
}

func retryAuditRoomChargeTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, exceptionID int64, night date.Date) error {
	if _, err := PostNightCharge(ctx, prop, actor, stay.ID, &night); err != nil {
		return err
	}
	if err := resolveAuditException(ctx, prop.ID, exceptionID, actor); err != nil {
		return err
	}
	return core.LogActivity(ctx, &prop.ID, actor, "reservation.room_charge_retried", "stay", stay.ID,
		map[string]any{"exception_id": exceptionID, "night": night.String()})
}

func DismissAuditException(ctx context.Context, prop *models.Property, actor *models.User, exceptionID int64, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ErrReasonRequired
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		ex, err := lockAuditException(ctx, prop.ID, exceptionID)
		if err != nil {
			return err
		}
		if ex.ResolvedAt != nil {
			return ErrAuditExceptionResolved
		}
		if _, err := carriedExceptionDate(ctx, prop, ex.NightAuditID); err != nil {
			return err
		}
		if err := resolveAuditException(ctx, prop.ID, ex.ID, actor); err != nil {
			return err
		}
		subject, id := "night_audit_exception", ex.ID
		if ex.StayID != nil {
			subject, id = "stay", *ex.StayID
		}
		return core.LogActivity(ctx, &prop.ID, actor, "night_audit.exception_dismissed", subject, id,
			map[string]any{"exception_id": ex.ID, "reason": reason})
	})
}

func resolveAuditException(ctx context.Context, propertyID, id int64, actor *models.User) error {
	now := date.Now(ctx)
	_, err := db.Exec(ctx, "update night_audit_exceptions set resolved_at = ?, resolved_by = ?, updated_at = ? where property_id = ? and id = ?",
		now, actorID(actor), now, propertyID, id)
	return err
}
