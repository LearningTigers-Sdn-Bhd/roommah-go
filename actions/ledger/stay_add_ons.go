package ledger

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrAddOnStayClosed = errors.New("Add-ons can only be changed on confirmed or checked-in stays.")
	ErrAddOnDate       = errors.New("Choose a service date in the stay on or after the business date.")
	ErrAddOnPosted     = errors.New("This add-on is posted. Reverse the folio line to correct it.")
	ErrAddOnAmount     = errors.New("Enter an add-on price of zero or more with up to two decimal places.")
	ErrTooManyAddOns   = errors.New("Add at most 50 extras per stay.")
)

func IsStayAddOnError(err error) bool {
	return errors.Is(err, ErrAddOnStayClosed) || errors.Is(err, ErrAddOnDate) || errors.Is(err, ErrAddOnPosted) ||
		errors.Is(err, ErrAddOnAmount) || errors.Is(err, ErrChargeNotFound) || errors.Is(err, ErrChargeQuantityInvalid) ||
		errors.Is(err, ErrChargeOverrideNotAllowed) || errors.Is(err, ErrTooManyAddOns)
}

type StayAddOnInput struct {
	ChargeItemID int64            `json:"charge_item_id"`
	Quantity     *int             `json:"quantity"`
	UnitAmount   *numeric.Decimal `json:"unit_amount"`
	ServiceDate  *date.Date       `json:"service_date"`
}

func AddStayAddOn(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input StayAddOnInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return err
		}
		return addStayAddOnLocked(ctx, prop, actor, stay, input, nil)
	})
}

// AddStayAddOnTx links each add-on before it can post, under the caller's transaction and stay lock.
func AddStayAddOnTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, input StayAddOnInput, link func(int64) error) error {
	return addStayAddOnLocked(ctx, prop, actor, stay, input, link)
}

func addStayAddOnLocked(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, input StayAddOnInput, link func(int64) error) error {
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("id", input.ChargeItemID).WhereEq("active", true).First(ctx)
	if db.IsNotFound(err) {
		return ErrChargeNotFound
	}
	if err != nil {
		return err
	}
	if !canEditStayAddOns(stay.Status) {
		return ErrAddOnStayClosed
	}
	rows, err := resolveStayAddOnRows(ctx, prop, stay, item, input)
	if err != nil {
		return err
	}
	for i := range rows {
		if err := model.Create(ctx, &rows[i]); err != nil {
			return err
		}
		if link != nil {
			if err := link(rows[i].ID); err != nil {
				return err
			}
		}
		if stay.IsDayUse() && stay.Status == models.StayCheckedIn {
			if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
				return err
			}
			if err := postStayAddOnLocked(ctx, prop, actor, stay, rows[i]); err != nil {
				return err
			}
		}
	}
	return core.LogActivity(ctx, &prop.ID, actor, "reservation.add_on_added", "stay", stay.ID, map[string]any{
		"charge_item_id": item.ID, "rows": len(rows),
	})
}

func RemoveStayAddOn(ctx context.Context, prop *models.Property, actor *models.User, stayID, addOnID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return err
		}
		if !canEditStayAddOns(stay.Status) {
			return ErrAddOnStayClosed
		}
		row, err := model.Query[models.StayAddOn]().WhereEq("stay_id", stayID).WhereEq("id", addOnID).First(ctx)
		if err != nil {
			return err
		}
		if row.FolioLineID != nil {
			return ErrAddOnPosted
		}
		if _, err := db.Exec(ctx, "delete from stay_add_ons where stay_id = ? and id = ? and folio_line_id is null", stayID, addOnID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "reservation.add_on_removed", "stay", stay.ID, map[string]any{"add_on_id": row.ID})
	})
}

func canEditStayAddOns(status models.StayStatus) bool {
	return status == models.StayConfirmed || status == models.StayCheckedIn
}

func StayAddOnOptions(ctx context.Context, propertyID int64) ([]models.ChargeItem, error) {
	return model.Query[models.ChargeItem]().WhereEq("property_id", propertyID).WhereEq("active", true).OrderBy("position").OrderBy("id").Get(ctx)
}
