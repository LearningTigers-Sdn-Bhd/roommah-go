package ledger

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/housekeeping"
	"app/models"
)

type groupCheckOutOutcome struct {
	result        GroupCheckOutResult
	checkedOut    []models.Stay
	onlineByFolio []groupOnlineRefund
}

type groupOnlineRefund struct {
	folio  models.Folio
	refund reservedOnlineRefund
}

// CheckOutStayGroup checks out ready stays and settles money-to-settle stays of one group in one all-or-nothing transaction.
func CheckOutStayGroup(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, input GroupCheckOutInput) (GroupCheckOutResult, error) {
	if strings.TrimSpace(input.IdempotencyKey) == "" {
		input.IdempotencyKey = core.RandomHexToken(8)
	}
	outcome, err := db.TransactionValue(ctx, func(ctx context.Context) (groupCheckOutOutcome, error) {
		return checkOutStayGroupTx(ctx, prop, actor, groupID, input)
	})
	if err != nil {
		return GroupCheckOutResult{}, err
	}
	for _, stay := range outcome.checkedOut {
		dispatchPostStayTransitionEffects(ctx, prop, actor, stay, models.StayCheckedOut)
	}
	for _, item := range outcome.onlineByFolio {
		if _, err := SubmitOnlineRefund(ctx, prop, actor, item.refund.refund, item.refund.gateway, item.folio); err != nil {
			return outcome.result, err
		}
	}
	return outcome.result, nil
}

func checkOutStayGroupTx(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, input GroupCheckOutInput) (groupCheckOutOutcome, error) {
	folios, err := lockGroupFolios(ctx, prop.ID, groupID)
	if err != nil {
		return groupCheckOutOutcome{}, err
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return groupCheckOutOutcome{}, err
	}
	stays, err := validateGroupCheckOutRowsTx(ctx, prop, groupID, input)
	if err != nil {
		return groupCheckOutOutcome{}, err
	}
	master, payerFolio, err := resolveGroupCheckOutTargets(folios, stays, input)
	if err != nil {
		return groupCheckOutOutcome{}, err
	}
	state := &groupCheckOutState{
		prop: prop, actor: actor, groupID: groupID, input: input,
		folios: folios, stays: stays, master: master, payerFolio: payerFolio,
		handled: map[int64]bool{},
		pool:    numeric.FromInt(0).Round(2),
		result: GroupCheckOutResult{
			Collected: numeric.FromInt(0).Round(2), Refunded: numeric.FromInt(0).Round(2), MovedToMaster: numeric.FromInt(0).Round(2),
		},
	}
	if err := state.runMovesAndOnePayment(ctx); err != nil {
		return groupCheckOutOutcome{}, err
	}
	if err := state.runRows(ctx); err != nil {
		return groupCheckOutOutcome{}, err
	}
	if err := state.settleMasterTx(ctx); err != nil {
		return groupCheckOutOutcome{}, err
	}
	err = core.LogActivity(ctx, &prop.ID, actor, "reservation.group_checked_out", "stay_group", groupID, map[string]any{
		"checked_out_stay_ids": state.result.CheckedOutStayIDs,
		"settled_stay_ids":     state.result.SettledStayIDs,
		"collected":            state.result.Collected.String(),
		"refunded":             state.result.Refunded.String(),
		"moved_to_master":      state.result.MovedToMaster.String(),
		"one_payment":          input.OnePayment != nil,
		"business_date":        prop.BusinessDate.String(),
	})
	return groupCheckOutOutcome{result: state.result, checkedOut: state.checkedOut, onlineByFolio: state.online}, err
}

type groupCheckOutState struct {
	prop       *models.Property
	actor      *models.User
	groupID    int64
	input      GroupCheckOutInput
	folios     map[int64]models.Folio
	stays      map[int64]models.Stay
	master     *models.Folio
	payerFolio *models.Folio
	handled    map[int64]bool
	pool       numeric.Decimal
	checkedOut []models.Stay
	online     []groupOnlineRefund
	result     GroupCheckOutResult
}

func resolveGroupCheckOutTargets(folios map[int64]models.Folio, stays map[int64]models.Stay, input GroupCheckOutInput) (*models.Folio, *models.Folio, error) {
	var master *models.Folio
	unitFolioByStay := map[int64]models.Folio{}
	for _, f := range folios {
		if f.Status != models.FolioOpen {
			continue
		}
		if f.MasterStayGroupID != nil && master == nil {
			copyF := f
			master = &copyF
		}
		if f.StayID != nil {
			unitFolioByStay[*f.StayID] = f
		}
	}
	if input.OnePayment == nil {
		return master, nil, nil
	}
	var payerRow *GroupCheckOutRowInput
	for i := range input.Rows {
		if input.Rows[i].StayID == input.OnePayment.PayerStayID {
			payerRow = &input.Rows[i]
			break
		}
	}
	if payerRow == nil || payerRow.Choice == GroupChoiceMove || payerRow.Choice == GroupChoiceRefund {
		return nil, nil, ErrGroupInvalidPayer
	}
	stay := stays[payerRow.StayID]
	if stay.Status != models.StayCheckedIn && stay.Status != models.StayCheckedOut {
		return nil, nil, ErrGroupInvalidPayer
	}
	f, ok := unitFolioByStay[stay.ID]
	if !ok {
		return nil, nil, ErrGroupInvalidPayer
	}
	return master, &f, nil
}

func (s *groupCheckOutState) runRows(ctx context.Context) error {
	for _, row := range s.input.Rows {
		stay := s.stays[row.StayID]
		if err := s.settleRowTx(ctx, stay, row); err != nil {
			return err
		}
		if stay.Status == models.StayCheckedIn {
			if err := s.checkOutUnitRowTx(ctx, &stay); err != nil {
				return err
			}
			s.result.CheckedOutStayIDs = append(s.result.CheckedOutStayIDs, stay.ID)
			s.checkedOut = append(s.checkedOut, stay)
		} else {
			if err := s.closeSettledIfCheckedOutTx(ctx, stay); err != nil {
				return err
			}
			s.result.SettledStayIDs = append(s.result.SettledStayIDs, stay.ID)
		}
	}
	return nil
}

func (s *groupCheckOutState) settleRowTx(ctx context.Context, stay models.Stay, row GroupCheckOutRowInput) error {
	if s.handled[stay.ID] || (s.input.OnePayment != nil && row.Choice == GroupChoiceCollect) {
		return s.assertUnitFolioZeroTx(ctx, stay.ID)
	}
	if row.Choice == GroupChoiceCollect {
		if err := s.collectOnUnitFolioTx(ctx, stay, row); err != nil {
			return err
		}
	} else if row.Choice == GroupChoiceRefund {
		amount, err := numeric.Parse(strings.TrimSpace(row.Amount))
		if err != nil || amount.Sign() <= 0 || !amount.Equal(amount.Round(2)) {
			return ErrAmountInvalid
		}
		folio, err := lockActiveFolio(ctx, s.prop.ID, stay.ID)
		if err != nil {
			return err
		}
		if err := s.refundOnUnitFolioTx(ctx, folio, amount.Round(2), fmt.Sprintf("%s:%d", s.input.IdempotencyKey, stay.ID)); err != nil {
			return err
		}
	}
	return s.assertUnitFolioZeroTx(ctx, stay.ID)
}

func (s *groupCheckOutState) assertUnitFolioZeroTx(ctx context.Context, stayID int64) error {
	folio, err := lockActiveFolio(ctx, s.prop.ID, stayID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	bal, err := FolioBalance(ctx, folio.ID)
	if err != nil {
		return err
	}
	if !bal.IsZero() {
		return fmt.Errorf("%w (%s %s)", ErrBalanceNotZero, s.prop.Currency, bal.Round(2))
	}
	return nil
}

func (s *groupCheckOutState) checkOutUnitRowTx(ctx context.Context, stay *models.Stay) error {
	if stay.IsDayUse() {
		if err := prepareDayUseTransition(ctx, s.prop, stay, models.StayCheckedOut); err != nil {
			return err
		}
	}
	now := date.Now(ctx)
	stay.Status, stay.CheckedOutAt = models.StayCheckedOut, &now
	if err := model.Save(ctx, stay); err != nil {
		return err
	}
	if err := housekeeping.CreateTurnoverTaskFromCheckout(ctx, s.prop, *stay); err != nil {
		return err
	}
	if err := recordStayTransitionWebhook(ctx, s.prop, *stay, models.StayCheckedOut); err != nil {
		return err
	}
	if err := core.LogActivity(ctx, &s.prop.ID, s.actor, "reservation.unit_checked_out", "stay", stay.ID, map[string]any{
		"group_id": s.groupID, "business_date": s.prop.BusinessDate.String(),
	}); err != nil {
		return err
	}
	return s.closeSettledIfCheckedOutTx(ctx, *stay)
}

func (s *groupCheckOutState) closeSettledIfCheckedOutTx(ctx context.Context, stay models.Stay) error {
	if stay.Status != models.StayCheckedOut || s.actor == nil {
		return nil
	}
	folio, err := lockActiveFolio(ctx, s.prop.ID, stay.ID)
	if db.IsNotFound(err) || (err == nil && folio.Status != models.FolioOpen) {
		return nil
	}
	if err != nil {
		return err
	}
	return closeSettledUnitFolioTx(ctx, s.prop, s.actor, folio)
}
