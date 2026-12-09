package seeders

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/actions/operations"
	"app/models"
)

func (b *scenarioBench) rollForward(ctx context.Context) error {
	days := []func(context.Context) error{
		b.dayZero, b.dayOne, b.dayTwo, b.dayThree, b.dayFour, b.dayFive, b.daySix,
	}
	for dayIdx, fn := range days {
		if err := fn(ctx); err != nil {
			return fmt.Errorf("day D%d: %w", dayIdx, err)
		}
		res, err := ledger.RunNightAudit(ctx, &b.property, &b.owner, models.AuditTriggerManual, false, "")
		if err != nil {
			return fmt.Errorf("night audit D%d: %w", dayIdx, err)
		}
		b.property.BusinessDate = res.NextDate
	}
	return nil
}

func (b *scenarioBench) dayZero(ctx context.Context) error {
	return b.checkIn(ctx, "S1", nil)
}

func (b *scenarioBench) dayOne(ctx context.Context) error {
	if err := b.checkIn(ctx, "G7", []int{0}); err != nil {
		return err
	}
	if err := b.cancel(ctx, "S12", nil); err != nil {
		return err
	}
	if err := b.cancel(ctx, "G5", nil); err != nil {
		return err
	}
	return b.payMasterAdvance(ctx, "G8", "500.00")
}

func (b *scenarioBench) dayTwo(ctx context.Context) error {
	if err := b.settleAndCheckOut(ctx, "S1", nil); err != nil {
		return err
	}
	if err := b.checkIn(ctx, "S10", nil); err != nil {
		return err
	}
	if err := b.cancel(ctx, "G4", []int{0}); err != nil {
		return err
	}
	if err := b.cancel(ctx, "G6", []int{0}); err != nil {
		return err
	}
	return b.addUnitToG9(ctx)
}

func (b *scenarioBench) dayThree(ctx context.Context) error {
	if err := b.checkIn(ctx, "S9", nil); err != nil {
		return err
	}
	if _, err := ledger.TransitionStayStatus(ctx, &b.property, &b.owner, b.singles["S12"].ID, models.StayConfirmed, "The guest rebooked the same dates."); err != nil {
		return err
	}
	if err := b.settleAndCheckOut(ctx, "G7", []int{0}); err != nil {
		return err
	}
	return b.checkIn(ctx, "B2", []int{0, 1, 2})
}

func (b *scenarioBench) dayFour(ctx context.Context) error {
	if err := b.checkIn(ctx, "S8", nil); err != nil {
		return err
	}
	return b.earlyCheckOut(ctx, "S10", 0, "Family emergency, flying home.")
}

func (b *scenarioBench) dayFive(ctx context.Context) error {
	if err := b.extendStay(ctx, "S9", 8); err != nil {
		return err
	}
	if err := b.checkIn(ctx, "S11", nil); err != nil {
		return err
	}
	if err := b.checkIn(ctx, "G2", nil); err != nil {
		return err
	}
	if err := b.checkIn(ctx, "B1", nil); err != nil {
		return err
	}
	return b.earlyCheckOut(ctx, "B2", 0, "Moving on to Sandakan early.")
}

func (b *scenarioBench) daySix(ctx context.Context) error {
	if err := b.moveToOtherUnit(ctx, b.singles["S8"].ID, b.day(6), "Air conditioning broke in the first room."); err != nil {
		return err
	}
	if err := b.checkIn(ctx, "G1", []int{0, 1}); err != nil {
		return err
	}
	if err := b.chargeLaundryOnG2(ctx); err != nil {
		return err
	}
	return b.checkIn(ctx, "G3", nil)
}

func (b *scenarioBench) staysFor(ctx context.Context, code string, indexes []int) ([]models.Stay, error) {
	if s, ok := b.singles[code]; ok {
		fresh, err := model.Find[models.Stay](ctx, s.ID)
		return []models.Stay{fresh}, err
	}
	grp, ok := b.groups[code]
	if !ok {
		return nil, fmt.Errorf("unknown scenario %s", code)
	}
	all, err := model.Query[models.Stay]().WhereEq("property_id", b.property.ID).WhereEq("stay_group_id", grp.ID).OrderBy("id").Get(ctx)
	if err != nil || indexes == nil {
		return all, err
	}
	picked := make([]models.Stay, 0, len(indexes))
	for _, idx := range indexes {
		picked = append(picked, all[idx])
	}
	return picked, nil
}

func (b *scenarioBench) checkIn(ctx context.Context, code string, indexes []int) error {
	stays, err := b.staysFor(ctx, code, indexes)
	if err != nil {
		return err
	}
	for _, s := range stays {
		if _, err := ledger.TransitionStayStatus(ctx, &b.property, &b.owner, s.ID, models.StayCheckedIn); err != nil {
			return fmt.Errorf("%s check-in stay %d: %w", code, s.ID, err)
		}
	}
	return nil
}

func (b *scenarioBench) cancel(ctx context.Context, code string, indexes []int) error {
	stays, err := b.staysFor(ctx, code, indexes)
	if err != nil {
		return err
	}
	for _, s := range stays {
		if _, err := ledger.CancelStay(ctx, &b.property, &b.owner, s.ID, ledger.StaffCancelInput{
			Reason: "The guest cancelled by phone.",
		}); err != nil {
			return fmt.Errorf("%s cancel stay %d: %w", code, s.ID, err)
		}
	}
	return nil
}

func (b *scenarioBench) settleUnitFolio(ctx context.Context, code string, stay models.Stay) error {
	folio, err := model.Query[models.Folio]().WhereEq("property_id", b.property.ID).WhereEq("stay_id", stay.ID).WhereEq("status", models.FolioOpen).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	bal, err := ledger.FolioBalance(ctx, folio.ID)
	if err != nil || bal.Sign() <= 0 {
		return err
	}
	cash, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", b.property.ID).WhereEq("type", models.MethodCash).WhereEq("active", true).First(ctx)
	if err != nil {
		return err
	}
	_, err = ledger.RecordPayment(ctx, &b.property, &b.owner, stay.ID, ledger.RecordPaymentInput{
		PaymentMethodID: new(cash.ID), Purpose: models.PurposeSettlement, Amount: bal,
		IdempotencyKey: fmt.Sprintf("scenarios:%s:settle:%d", code, stay.ID),
	})
	return err
}

func (b *scenarioBench) settleAndCheckOut(ctx context.Context, code string, indexes []int) error {
	stays, err := b.staysFor(ctx, code, indexes)
	if err != nil {
		return err
	}
	for _, s := range stays {
		if err := b.settleUnitFolio(ctx, code, s); err != nil {
			return err
		}
		if _, err := ledger.CloseFolio(ctx, &b.property, &b.owner, s.ID); err != nil && !db.IsNotFound(err) {
			return err
		}
		if _, err := ledger.TransitionStayStatus(ctx, &b.property, &b.owner, s.ID, models.StayCheckedOut); err != nil {
			return err
		}
	}
	return nil
}

func (b *scenarioBench) earlyCheckOut(ctx context.Context, code string, index int, reason string) error {
	stays, err := b.staysFor(ctx, code, []int{index})
	if err != nil {
		return err
	}
	if err := b.settleUnitFolio(ctx, code, stays[0]); err != nil {
		return err
	}
	_, err = ledger.EarlyCheckOutStay(ctx, &b.property, &b.owner, stays[0].ID, ledger.EarlyCheckOutInput{
		Reason: reason, IdempotencyKey: fmt.Sprintf("scenarios:%s:early:%d", code, stays[0].ID),
	})
	return err
}

func (b *scenarioBench) extendStay(ctx context.Context, code string, depOffset int) error {
	stays, err := b.staysFor(ctx, code, nil)
	if err != nil {
		return err
	}
	s := stays[0]
	newDep := b.day(depOffset)
	units, err := model.Query[models.Unit]().WhereEq("property_id", b.property.ID).
		WhereEq("unit_type_id", s.UnitTypeID).WhereEq("status", models.UnitAvailable).
		WhereNull("archived_at").OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	candidates := make([]int64, 0, len(units))
	if s.UnitID != nil {
		candidates = append(candidates, *s.UnitID)
	}
	for _, u := range units {
		if s.UnitID == nil || u.ID != *s.UnitID {
			candidates = append(candidates, u.ID)
		}
	}
	for _, unitID := range candidates {
		_, err = operations.UpdateStayTimeline(ctx, &b.property, &b.owner, s.ID, operations.TimelineEditInput{
			UnitID: unitID, ArrivalDate: s.ArrivalDate, DepartureDate: newDep, Reason: new("Extended stay."),
		})
		if err == nil || !errors.Is(err, inventory.ErrUnitNotAvailable) {
			return err
		}
	}
	return fmt.Errorf("no free unit to extend %s to %s", code, newDep)
}

func (b *scenarioBench) moveToOtherUnit(ctx context.Context, stayID int64, fromNight date.Date, reason string) error {
	stay, err := model.Find[models.Stay](ctx, stayID)
	if err != nil {
		return err
	}
	preview, err := ledger.PreviewStayUnitAssignment(ctx, &b.property, stayID, &fromNight)
	if err != nil {
		return err
	}
	for _, u := range preview.FreeUnits {
		if stay.UnitID == nil || u.ID != *stay.UnitID {
			_, err = ledger.AssignStayUnit(ctx, &b.property, &b.owner, stayID, u.ID, &fromNight, reason)
			return err
		}
	}
	return fmt.Errorf("no alternative free unit for stay %d", stayID)
}

func (b *scenarioBench) addUnitToG9(ctx context.Context) error {
	g, err := b.nextGuest()
	if err != nil {
		return err
	}
	in := b.line("Standard Double", "Room Only", 10, 13, 2)
	in.Notes = new("[G9] A third room is added later.")
	stay, err := ledger.AddStayGroupUnit(ctx, &b.property, &b.owner, b.groups["G9"].ID, in)
	if err != nil {
		return err
	}
	_, err = ledger.ChangeStayGuests(ctx, &b.property, &b.owner, stay.ID, g.ID, []int64{g.ID})
	return err
}

func (b *scenarioBench) payMasterAdvance(ctx context.Context, code, amount string) error {
	grp := b.groups[code]
	master, err := model.Query[models.Folio]().WhereEq("property_id", b.property.ID).WhereEq("master_stay_group_id", grp.ID).WhereEq("status", models.FolioOpen).First(ctx)
	if err != nil {
		return err
	}
	bank, err := model.Query[models.PaymentMethodConfig]().WhereEq("property_id", b.property.ID).WhereEq("type", models.MethodBankTransfer).WhereEq("active", true).First(ctx)
	if err != nil {
		return err
	}
	_, err = ledger.RecordGroupPayment(ctx, &b.property, &b.owner, grp.ID, master.ID, ledger.RecordPaymentInput{
		PaymentMethodID: new(bank.ID), Purpose: models.PurposeAdvance, Amount: numeric.MustParse(amount),
		Reference: new("REF-G8ADV1"), IdempotencyKey: fmt.Sprintf("scenarios:%s:advance", code),
	})
	return err
}

func (b *scenarioBench) chargeLaundryOnG2(ctx context.Context) error {
	stays, err := b.staysFor(ctx, "G2", []int{0})
	if err != nil {
		return err
	}
	item := b.items["LAUNDRY_BAG"]
	_, err = ledger.PostManualCharge(ctx, &b.property, &b.owner, stays[0].ID, ledger.ManualChargeInput{
		ChargeItemID: new(item.ID), Quantity: 1, UnitAmount: *item.DefaultAmount, IdempotencyKey: "scenarios:g2:laundry",
	})
	return err
}
