package ledger

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/housekeeping"
	"app/actions/inventory"
	"app/events"
	"app/models"
)

var (
	ErrStayTransitionInvalid = errors.New("this status transition is not allowed")
	ErrStayGuestsEmpty       = errors.New("a reservation must have at least one guest")
	ErrRemarkKindInvalid     = errors.New("invalid remark kind")
)

type StaySummary struct {
	SalesPerson     *SalesPersonOption           `json:"sales_person"`
	Stay            models.Stay                  `json:"stay"`
	Guests          []models.StayGuest           `json:"guests"`
	Remarks         []models.StayRemark          `json:"remarks"`
	Nights          []models.StayNight           `json:"nights"`
	TotalStayAmount numeric.Decimal              `json:"total_stay_amount"`
	FolioBalance    numeric.Decimal              `json:"folio_balance"`
	BankAccounts    []models.PropertyBankAccount `json:"bank_accounts"`
	PaymentNotes    *string                      `json:"payment_notes"`
}

type ChangeStayGuestsResult struct {
	Guests     []models.StayGuest
	TaxWarning string
}

func ChangeStayGuests(ctx context.Context, prop *models.Property, actor *models.User, stayID, primaryGuestID int64, guestIDs []int64) ([]models.StayGuest, error) {
	res, err := ChangeStayGuestsWithWarning(ctx, prop, actor, stayID, primaryGuestID, guestIDs)
	return res.Guests, err
}

func ChangeStayGuestsWithWarning(ctx context.Context, prop *models.Property, actor *models.User, stayID, primaryGuestID int64, guestIDs []int64) (ChangeStayGuestsResult, error) {
	if len(guestIDs) == 0 && primaryGuestID > 0 {
		guestIDs = []int64{primaryGuestID}
	}
	if len(guestIDs) == 0 {
		return ChangeStayGuestsResult{}, ErrStayGuestsEmpty
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (ChangeStayGuestsResult, error) {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return ChangeStayGuestsResult{}, err
		}

		unique := dedupeIDs(guestIDs, primaryGuestID)
		if ut, uErr := model.Find[models.UnitType](ctx, stay.UnitTypeID); uErr == nil && ut.IsBedType() && len(unique) > 1 {
			return ChangeStayGuestsResult{}, ErrBedUnitFull
		}
		for _, gid := range unique {
			if _, err := model.Query[models.Guest]().WhereEq("id", gid).WhereEq("property_id", prop.ID).WhereNull("merged_into_id").First(ctx); err != nil {
				return ChangeStayGuestsResult{}, err
			}
		}

		if primaryGuestID == 0 {
			primaryGuestID = unique[0]
		}
		prevPrimaryID := stay.GuestID
		if _, err := db.Exec(ctx, "update stays set guest_id = ?, updated_at = ? where id = ?", primaryGuestID, date.Now(ctx), stay.ID); err != nil {
			return ChangeStayGuestsResult{}, err
		}
		if _, err := db.Exec(ctx, "delete from stay_guests where stay_id = ?", stay.ID); err != nil {
			return ChangeStayGuestsResult{}, err
		}

		saved := make([]models.StayGuest, 0, len(unique))
		for _, gid := range unique {
			sg := models.StayGuest{StayID: stay.ID, GuestID: gid, IsPrimary: gid == primaryGuestID}
			if err := model.Create(ctx, &sg); err != nil {
				return ChangeStayGuestsResult{}, err
			}
			saved = append(saved, sg)
		}

		warning, err := checkedOutGuestTaxWarningTx(ctx, prop, stay, prevPrimaryID, primaryGuestID)
		if err != nil {
			return ChangeStayGuestsResult{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "reservation.guests_updated", "stay", stay.ID, map[string]any{"primary_guest_id": primaryGuestID, "count": len(saved)})
		return ChangeStayGuestsResult{Guests: saved, TaxWarning: warning}, err
	})
}

func SaveStayRemarks(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, remarks map[models.RemarkKind]string) ([]models.StayRemark, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.StayRemark, error) {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return nil, err
		}

		existing, err := model.Query[models.StayRemark]().WhereEq("stay_id", stay.ID).Get(ctx)
		if err != nil {
			return nil, err
		}
		existingMap := map[models.RemarkKind]string{}
		for _, r := range existing {
			existingMap[r.Kind] = r.Body
		}

		var changedKinds []string
		for _, kind := range models.AllRemarkKinds() {
			nextBody := strings.TrimSpace(remarks[kind])
			prevBody := existingMap[kind]
			if nextBody == prevBody {
				continue
			}
			changedKinds = append(changedKinds, string(kind))
			if nextBody == "" {
				if _, err := db.Exec(ctx, "delete from stay_remarks where stay_id = ? and kind = ?", stay.ID, kind); err != nil {
					return nil, err
				}
				continue
			}
			_, err := db.Exec(ctx, `
				insert into stay_remarks (property_id, stay_id, kind, body, created_at, updated_at)
				values (?, ?, ?, ?, now(), now())
				on conflict (stay_id, kind) do update set body = excluded.body, updated_at = now()
			`, prop.ID, stay.ID, kind, nextBody)
			if err != nil {
				return nil, err
			}
		}

		if len(changedKinds) > 0 {
			sort.Strings(changedKinds)
			// Log changed remark kinds only, never the text (dietary remarks can contain health info).
			if err := core.LogActivity(ctx, new(prop.ID), actor, "reservation.remarks_updated", "stay", stay.ID, map[string]any{"kinds": changedKinds}); err != nil {
				return nil, err
			}
		}

		return model.Query[models.StayRemark]().WhereEq("stay_id", stay.ID).OrderBy("kind").Get(ctx)
	})
}

func TransitionStayStatus(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, next models.StayStatus, reasons ...string) (models.Stay, error) {
	stay, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		return transitionStayStatusTx(ctx, prop, actor, stayID, next, reasons)
	})
	if err != nil {
		return models.Stay{}, err
	}
	dispatchPostStayTransitionEffects(ctx, prop, actor, stay, next)
	return stay, nil
}

func transitionStayStatusTx(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, next models.StayStatus, reasons []string) (models.Stay, error) {
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return models.Stay{}, err
	}
	if !stay.Status.CanTransitionTo(next) {
		return models.Stay{}, ErrStayTransitionInvalid
	}
	if next == models.StayCheckedIn {
		if err := requireCheckInNationalityTx(ctx, prop, stay); err != nil {
			return models.Stay{}, err
		}
		if stay.StayGroupID != nil {
			if err := checkInCompanyCredit(ctx, prop, actor, *stay.StayGroupID, reasons); err != nil {
				return models.Stay{}, err
			}
		}
	}
	stay, err = ensureUnitForTransitionTx(ctx, prop, actor, stay, next)
	if err != nil {
		return models.Stay{}, err
	}
	prev := stay.Status
	now := date.Now(ctx)
	stay.Status = next
	switch next {
	case models.StayCheckedIn:
		stay.CheckedInAt = &now
	case models.StayCheckedOut:
		stay.CheckedOutAt = &now
	case models.StayCancelled:
		stay.CancelledAt = &now
	}
	if err := model.Save(ctx, &stay); err != nil {
		return models.Stay{}, err
	}
	if err := runStayTransitionSideEffectsTx(ctx, prop, actor, stay, next); err != nil {
		return models.Stay{}, err
	}
	details := map[string]any{"from": prev, "to": next}
	if next == models.StayCancelled || next == models.StayNoShow {
		if details, err = stayRemovalDetails(ctx, stay, details, reasons); err != nil {
			return models.Stay{}, err
		}
	}
	return stay, core.LogActivity(ctx, new(prop.ID), actor, "reservation.status_changed", "stay", stay.ID, details)
}

func ensureUnitForTransitionTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, next models.StayStatus) (models.Stay, error) {
	if stay.IsDayUse() {
		err := prepareDayUseTransition(ctx, prop, &stay, next)
		return stay, err
	}
	if next == models.StayCheckedIn && stay.UnitID == nil && stay.BedID == nil {
		autoOn, err := autoAssignUnitsEnabled(ctx, prop.ID)
		if err != nil {
			return stay, err
		}
		if autoOn {
			assigned, err := autoAssignLockedStayTx(ctx, prop, actor, stay, stay.ArrivalDate)
			if err == nil {
				stay = assigned
			} else if !errors.Is(err, ErrNoFreeUnit) {
				return stay, err
			}
		}
		if stay.UnitID == nil && stay.BedID == nil {
			return stay, inventory.ErrUnitNotAvailable
		}
	}
	if (stay.Status == models.StayCancelled || stay.Status == models.StayNoShow) && next == models.StayConfirmed {
		if stay.BedID != nil {
			free, err := inventory.IsBedFree(ctx, prop.ID, *stay.BedID, stay.ArrivalDate, stay.DepartureDate)
			if err != nil {
				return stay, err
			}
			if !free {
				return stay, inventory.ErrBedNotAvailable
			}
		} else if stay.UnitID != nil {
			free, err := inventory.IsUnitFree(ctx, prop.ID, *stay.UnitID, stay.ArrivalDate, stay.DepartureDate)
			if err != nil {
				return stay, err
			}
			if !free {
				return stay, inventory.ErrUnitNotAvailable
			}
		}
	}
	return stay, nil
}

func runStayTransitionSideEffectsTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, next models.StayStatus) error {
	if next == models.StayCheckedIn {
		if err := postUndatedAddOns(ctx, prop, actor, stay); err != nil {
			return err
		}
		if stay.IsDayUse() {
			if err := postDayUse(ctx, prop, actor, stay); err != nil {
				return err
			}
		} else if _, err := PostMissedNightsTx(ctx, prop, actor, stay); err != nil {
			return err
		}
	}
	if next == models.StayCheckedOut {
		if err := housekeeping.CreateTurnoverTaskFromCheckout(ctx, prop, stay); err != nil {
			return err
		}
	}
	if next == models.StayCancelled || next == models.StayNoShow {
		if err := CancelEndedStayFacilityBookingsTx(ctx, prop, actor, stay.ID); err != nil {
			return err
		}
	}
	return recordStayTransitionWebhook(ctx, prop, stay, next)
}

func dispatchPostStayTransitionEffects(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, next models.StayStatus) {
	// Dispatch door lock sync first; any lock failure never blocks check-in or checkout.
	_ = event.Dispatch(ctx, events.StayPasscodeSyncNeeded{PropertyID: prop.ID, StayID: stay.ID, CheckedIn: next == models.StayCheckedIn})

	if next == models.StayCheckedIn {
		key := fmt.Sprintf("check_in_details:%d", stay.ID)
		_, _ = QueueGuestEmail(ctx, prop, actor, stay.ID, models.EmailCheckInDetails, GuestEmailOptions{
			IdempotencyKey: &key, SkipIfNoEmail: true,
		})
	} else if next == models.StayCheckedOut {
		key := fmt.Sprintf("checkout_receipt:%d", stay.ID)
		_, _ = QueueGuestEmail(ctx, prop, actor, stay.ID, models.EmailReceipt, GuestEmailOptions{
			IdempotencyKey: &key, SkipIfNoEmail: true,
		})
	}
	if !stay.IsDayUse() && (next == models.StayCancelled || next == models.StayNoShow || next == models.StayConfirmed) {
		_ = event.Dispatch(ctx, events.ChannelARIDirty{
			PropertyID: prop.ID, UnitTypeID: stay.UnitTypeID, Kind: models.ARIKindAvailability,
			From: stay.ArrivalDate, To: stay.DepartureDate.AddDays(-1),
		})
	}
}

func BuildStaySummary(ctx context.Context, prop *models.Property, stayID int64) (StaySummary, error) {
	stay, err := model.Query[models.Stay]().
		WhereEq("id", stayID).WhereEq("property_id", prop.ID).
		With("guest", "unit", "bed", "whole_unit", "unit_type", "rate_plan", "booking_source", "market_segment").First(ctx)
	if err != nil {
		return StaySummary{}, err
	}

	guests, err := model.Query[models.StayGuest]().WhereEq("stay_id", stay.ID).With("guest").OrderBy("id").Get(ctx)
	if err != nil {
		return StaySummary{}, err
	}
	remarks, err := model.Query[models.StayRemark]().WhereEq("stay_id", stay.ID).OrderBy("kind").Get(ctx)
	if err != nil {
		return StaySummary{}, err
	}
	nights, err := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(ctx)
	if err != nil {
		return StaySummary{}, err
	}

	total := sumStayNights(nights)
	if stay.DayUseAmount != nil {
		total = *stay.DayUseAmount
	}

	bankAccounts, err := core.AvailableBankAccounts(ctx, prop.ID)
	if err != nil {
		return StaySummary{}, err
	}
	printSettings, err := core.PropertyPrintSettings(ctx, prop.ID)
	if err != nil {
		return StaySummary{}, err
	}
	salesPerson, err := staySalesPerson(ctx, stay)
	if err != nil {
		return StaySummary{}, err
	}
	return StaySummary{
		Stay: stay, Guests: guests, Remarks: remarks, Nights: nights,
		TotalStayAmount: total, FolioBalance: staySummaryBalance(ctx, prop.ID, stay.ID),
		BankAccounts: bankAccounts, PaymentNotes: printSettings.PaymentNotes, SalesPerson: salesPerson,
	}, nil
}

func staySummaryBalance(ctx context.Context, propertyID, stayID int64) numeric.Decimal {
	folio, err := model.Query[models.Folio]().WhereEq("stay_id", stayID).WhereEq("property_id", propertyID).
		Where("status", "<>", models.FolioVoided).First(ctx)
	if err == nil {
		if balance, err := FolioBalance(ctx, folio.ID); err == nil {
			return balance
		}
	}
	return numeric.MustParse("0.00")
}

func dedupeIDs(ids []int64, primary int64) []int64 {
	seen := map[int64]bool{}
	var out []int64
	if primary > 0 {
		seen[primary] = true
		out = append(out, primary)
	}
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
