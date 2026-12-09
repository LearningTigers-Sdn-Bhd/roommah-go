package kiosk

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/ledger"
	"app/models"
)

func ConciergePaymentMode(stay models.Stay, settings models.PropertyConciergeSetting) models.GatewayMode {
	if stay.TestBooking || settings.TestPaymentsEnabled {
		return models.GatewayTest
	}
	return models.GatewayLive
}

func ConciergePaymentDue(ctx context.Context, p *models.Property, stay models.Stay, settings models.PropertyConciergeSetting, folioBalance string) (numeric.Decimal, error) {
	if stay.Status == models.StayConfirmed {
		expired, err := IsWalkInHoldExpired(ctx, p.ID, stay)
		if err != nil || expired {
			return numeric.Decimal{}, err
		}
		// A guest can pay during the arrival day while check-in itself still waits for the opening hour.
		today := core.PropertyToday(ctx, p.ID)
		if (today.Before(stay.ArrivalDate) && stay.KioskWalkInExpiresAt == nil) || conciergeStayEnded(ctx, p, stay) {
			return numeric.Decimal{}, nil
		}
		return checkInShortfall(ctx, p, stay, settings.SecurityDepositAmount)
	}
	if stay.Status == models.StayCheckedIn {
		return numeric.Parse(folioBalance)
	}
	return numeric.Decimal{}, nil
}

func StartConciergePayment(ctx context.Context, p *models.Property, stayID int64) (ledger.CurlecOrderResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (ledger.CurlecOrderResult, error) {
		stay, err := ledger.LockStay(ctx, p.ID, stayID)
		if err != nil {
			return ledger.CurlecOrderResult{}, err
		}
		settings, err := guestapp.LoadConciergeSettings(ctx, p)
		if err != nil {
			return ledger.CurlecOrderResult{}, err
		}
		statement, err := ledger.BuildFolioStatement(ctx, p, &stay)
		if err != nil {
			return ledger.CurlecOrderResult{}, err
		}
		balance := "0"
		if statement.Balance != nil {
			balance = *statement.Balance
		}
		due, err := ConciergePaymentDue(ctx, p, stay, settings, balance)
		if err != nil {
			return ledger.CurlecOrderResult{}, err
		}
		if due.Sign() <= 0 || statement.IsClosed {
			return ledger.CurlecOrderResult{}, ledger.ErrCurlecNothingDue
		}
		purpose := models.PurposeAdvance
		if stay.Status == models.StayCheckedIn {
			purpose = models.PurposeSettlement
		}
		return ledger.StartCurlecGuestOrder(ctx, p, stay, due, ConciergePaymentMode(stay, settings), purpose)
	})
}
