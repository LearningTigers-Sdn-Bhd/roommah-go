package kiosk

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

const PinOnlyCardRefusalMessage = "This property issues door PINs, not key cards. Use the PIN shown on screen."

type FolioView struct {
	Balance Money `json:"balance"`
	Settled bool  `json:"settled"`
}

type CheckOutResult struct {
	CheckedOut       bool `json:"checked_out"`
	InvoiceSent      bool `json:"invoice_sent"`
	PinRemovalQueued bool `json:"pin_removal_queued"`
}

func GetStayFolio(ctx context.Context, prop *models.Property, stay models.Stay) (FolioView, error) {
	balance, unposted, err := stayCheckoutSettlement(ctx, prop.ID, stay.ID)
	if err != nil {
		return FolioView{}, err
	}
	return FolioView{
		Balance: MoneyMinor(balance, prop.Currency),
		Settled: balance.IsZero() && unposted == 0,
	}, nil
}

func CheckOutStay(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, stay models.Stay) (CheckOutResult, error) {
	balance, unposted, err := stayCheckoutSettlement(ctx, prop.ID, stay.ID)
	if err != nil {
		return CheckOutResult{}, err
	}
	if !balance.IsZero() || unposted > 0 {
		return CheckOutResult{}, &RefusalError{
			Status:  409,
			Code:    "balance_not_settled",
			Message: "Your folio still has an unpaid balance or unposted nights. Settle it with our team before checking out.",
		}
	}

	folio, err := model.Query[models.Folio]().
		WhereEq("property_id", prop.ID).WhereEq("stay_id", stay.ID).WhereEq("status", models.FolioOpen).First(ctx)
	if err == nil {
		if _, closeErr := ledger.CloseFolio(ctx, prop, nil, stay.ID); closeErr != nil {
			if errors.Is(closeErr, ledger.ErrBalanceNotZero) || errors.Is(closeErr, ledger.ErrOnlineRefundPending) {
				return CheckOutResult{}, &RefusalError{
					Status:  409,
					Code:    "balance_not_settled",
					Message: "Your folio cannot be closed yet. Settle it with our team before checking out.",
				}
			}
			return CheckOutResult{}, &RefusalError{
				Status:  409,
				Code:    "server_error",
				Message: "Check-out could not be completed. Ask our team for help.",
			}
		}
		_ = folio
	} else if !db.IsNotFound(err) {
		return CheckOutResult{}, err
	}

	if _, err := ledger.TransitionStayStatus(ctx, prop, nil, stay.ID, models.StayCheckedOut); err != nil {
		return CheckOutResult{}, &RefusalError{
			Status:  409,
			Code:    "server_error",
			Message: "Check-out could not be completed. Ask our team for help.",
		}
	}

	if err := core.LogActivity(ctx, new(prop.ID), nil, "kiosk.checked_out", "stay", stay.ID, map[string]any{
		"kiosk_id": kiosk.ID,
	}); err != nil {
		return CheckOutResult{}, err
	}
	return CheckOutResult{CheckedOut: true, InvoiceSent: false, PinRemovalQueued: true}, nil
}

func stayCheckoutSettlement(ctx context.Context, propertyID, stayID int64) (numeric.Decimal, int, error) {
	zero := numeric.FromInt(0).Round(2)
	balance := zero
	folio, err := model.Query[models.Folio]().
		WhereEq("property_id", propertyID).WhereEq("stay_id", stayID).
		Where("status", "<>", models.FolioVoided).First(ctx)
	if err == nil {
		balance, err = ledger.FolioBalance(ctx, folio.ID)
		if err != nil {
			return zero, 0, err
		}
	} else if !db.IsNotFound(err) {
		return zero, 0, err
	}
	unposted, err := db.SelectOne[int](ctx, `
		select count(*)::int from stay_nights sn
		where sn.stay_id = ?
		  and not exists (select 1 from folio_lines fl where fl.idempotency_key = 'night:' || sn.id)
	`, stayID)
	return balance.Round(2), unposted, err
}
