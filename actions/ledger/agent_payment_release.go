package ledger

import (
	"context"
	"errors"

	"go.laravel.com/db"

	"app/models"
)

var ErrAgentBookingCannotRelease = errors.New("Only confirmed units on a booking with an overdue agent payment can be released.")

func ReleaseOverdueAgentUnits(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, reason string) error {
	stays, err := db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) ([]models.Stay, error) {
		return releaseOverdueAgentUnitsTx(ctx, prop, actor, groupID, reason)
	})
	if err != nil {
		return err
	}
	for _, stay := range stays {
		dispatchPostStayTransitionEffects(ctx, prop, actor, stay, models.StayCancelled)
	}
	return nil
}

func releaseOverdueAgentUnitsTx(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, reason string) ([]models.Stay, error) {
	group, err := LockStayGroup(ctx, prop.ID, groupID)
	if err != nil {
		return nil, err
	}
	ids, err := db.Select[int64](ctx, `
		select id from stays where property_id = ? and stay_group_id = ? and status = 'confirmed' order by id for update
	`, prop.ID, group.ID)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, ErrAgentBookingCannotRelease
	}
	if _, err := lockGroupFolios(ctx, prop.ID, group.ID); err != nil {
		return nil, err
	}
	schedule, err := ViewReservationPaymentSchedule(ctx, prop, group)
	if err != nil {
		return nil, err
	}
	stage, _, due := schedule.NextDue()
	if !due || stage.Status != models.PaymentStageOverdue {
		return nil, ErrAgentBookingCannotRelease
	}

	released := make([]models.Stay, 0, len(ids))
	for _, id := range ids {
		outcome, err := cancelStayTx(ctx, prop, actor, id, StaffCancelInput{Reason: reason})
		if err != nil {
			return nil, err
		}
		released = append(released, outcome.result.Stay)
	}
	return released, nil
}
