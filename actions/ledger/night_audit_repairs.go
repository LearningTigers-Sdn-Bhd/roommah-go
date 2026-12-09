package ledger

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/numeric"

	"app/events"
	"app/models"
)

type AuditReadinessFix string

const (
	AuditFixAssign AuditReadinessFix = "assign"
	AuditFixNoShow AuditReadinessFix = "no-show"
	AuditFixExtend AuditReadinessFix = "extend"
)

var ErrStaleAuditFix = errors.New("This readiness item changed. Refresh the page and check the stay.")

func lockReadinessDate(ctx context.Context, prop *models.Property) error {
	current, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
	if err != nil {
		return err
	}
	if current.BusinessDate != prop.BusinessDate {
		return ErrStaleAuditFix
	}
	return EnsureBusinessDateOpen(ctx, prop.ID, current.BusinessDate)
}

func FixAuditStay(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, fix AuditReadinessFix, fee *numeric.Decimal) error {
	stay, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		if err := lockReadinessDate(ctx, prop); err != nil {
			return models.Stay{}, err
		}
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return stay, err
		}
		return applyAuditStayFix(ctx, prop, actor, stay, fix, fee)
	})
	if err != nil {
		return err
	}
	switch fix {
	case AuditFixAssign:
		dispatchAssignmentEvents(ctx, prop.ID, stay, stay.UnitTypeID)
	case AuditFixNoShow:
		dispatchPostStayTransitionEffects(ctx, prop, actor, stay, models.StayNoShow)
	case AuditFixExtend:
		return event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: prop.ID, StayID: stay.ID})
	}
	return nil
}

func applyAuditStayFix(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, fix AuditReadinessFix, fee *numeric.Decimal) (models.Stay, error) {
	switch fix {
	case AuditFixAssign:
		if stay.Status != models.StayCheckedIn {
			break
		}
		unassigned, err := db.SelectOne[bool](ctx, `select exists(select 1 from stay_nights
			where stay_id = ? and date = ? and unit_id is null and bed_id is null)`, stay.ID, prop.BusinessDate)
		if err != nil {
			return stay, err
		}
		if unassigned {
			return autoAssignLockedStayTx(ctx, prop, actor, stay, prop.BusinessDate)
		}
	case AuditFixNoShow:
		if stay.LateArrivalExpected || fee == nil {
			break
		}
		currentFee, err := StayNoShowFee(ctx, prop.ID, stay.ID)
		if err != nil {
			return stay, err
		}
		if !fee.Equal(currentFee) {
			return stay, ErrPolicyFeeChanged
		}
		res, err := markStayNoShowTx(ctx, prop, actor, stay.ID, StaffNoShowInput{ExpectedFee: fee})
		return res.Stay, err
	case AuditFixExtend:
		if stay.Status == models.StayCheckedIn && stay.DepartureDate == prop.BusinessDate && !stay.IsDayUse() {
			return stay, extendOverdueStayOneNightTx(ctx, prop, actor, stay, prop.BusinessDate)
		}
	}
	return stay, ErrStaleAuditFix
}
