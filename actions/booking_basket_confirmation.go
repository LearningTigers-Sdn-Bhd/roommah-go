package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

type confirmedBookingUnit struct {
	Stay           models.Stay
	Deposit        numeric.Decimal
	AcceptedNights *string
}

func confirmAcceptedBookingTx(ctx context.Context, prop *models.Property, hold *models.BookingHold, paid, test bool) ([]confirmedBookingUnit, error) {
	extras, err := loadBookingUnits(ctx, *hold)
	if err != nil {
		return nil, err
	}
	units := bookedBasket(*hold, extras)
	if err := lockBookingTypes(ctx, prop.ID, units, true); err != nil {
		return nil, err
	}
	hold.Status = models.BookingExpired
	if err := model.Save(ctx, hold); err != nil {
		return nil, err
	}
	var assigned []bookingBasketUnit
	if !hold.ArrivalDate.Before(bookingToday(ctx, prop.ID)) {
		assigned, err = assignBookingBasket(ctx, prop, BookingSearch{Arrival: hold.ArrivalDate, Departure: hold.DepartureDate}, units, hold.ID)
	} else {
		err = inventory.ErrNoAvailability
	}
	if err != nil && (!paid || !errors.Is(err, inventory.ErrNoAvailability)) {
		return nil, err
	}
	confirmed, err := writeConfirmedBookingUnits(ctx, prop, *hold, extras, assigned, test)
	if err != nil {
		return nil, err
	}
	hold.Status, hold.StayID = models.BookingConfirmed, &confirmed[0].Stay.ID
	hold.GuestDetails, hold.GuestIPDigest = nil, nil
	if err := model.Save(ctx, hold); err != nil {
		return nil, err
	}
	if err := logBookingHold(ctx, *hold, "booking.confirmed"); err != nil {
		return nil, err
	}
	return confirmed, recordBookingARI(ctx, *hold)
}

func writeConfirmedBookingUnits(ctx context.Context, prop *models.Property, hold models.BookingHold, extras []models.BookingHoldUnit, assigned []bookingBasketUnit, test bool) ([]confirmedBookingUnit, error) {
	out := make([]confirmedBookingUnit, len(extras)+1)
	for i := range out {
		snapshot, deposit := bookingUnitSnapshot(hold, extras, i)
		if snapshot.AcceptedNights == nil {
			return nil, errors.New("booking has no accepted nightly prices")
		}
		var unitID *int64
		if assigned != nil {
			unitID = &assigned[i].UnitID
		}
		stay, err := createDirectStay(ctx, prop, snapshot, unitID, test)
		if err != nil {
			return nil, err
		}
		out[i] = confirmedBookingUnit{Stay: stay, Deposit: deposit, AcceptedNights: snapshot.AcceptedNights}
		if i > 0 {
			extras[i-1].StayID = &stay.ID
			if err := model.Save(ctx, &extras[i-1]); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func bookingUnitSnapshot(hold models.BookingHold, extras []models.BookingHoldUnit, i int) (models.BookingHold, numeric.Decimal) {
	if i == 0 {
		if hold.PrimaryDeposit != nil {
			return hold, *hold.PrimaryDeposit
		}
		return hold, hold.DueNow
	}
	unit := extras[i-1]
	hold.UnitID, hold.UnitTypeID, hold.RatePlanID = unit.UnitID, unit.UnitTypeID, unit.RatePlanID
	hold.Adults, hold.Children, hold.AcceptedNights = unit.Adults, unit.Children, unit.AcceptedNights
	hold.StayID = unit.StayID
	return hold, unit.Deposit
}

func settleBookingBasketPayment(ctx context.Context, prop *models.Property, gp *models.GatewayPayment, units []confirmedBookingUnit, ref, raw string) ([]models.Payment, error) {
	payments := make([]models.Payment, len(units))
	var posted numeric.Decimal
	for i, unit := range units {
		if unit.Deposit.Sign() <= 0 {
			continue
		}
		key := "curlec:" + gp.OrderID
		if i > 0 {
			key += fmt.Sprintf(":stay:%d", unit.Stay.ID)
		}
		payment, err := postCurlecStayPayment(ctx, prop, unit.Stay, unit.Deposit, gp.OrderID, ref, key)
		if err != nil {
			return nil, err
		}
		payments[i] = payment.Payment
		posted = posted.Add(payment.Payment.Amount)
		if gp.FolioID == nil {
			gp.FolioID = &payment.Folio.ID
		}
	}
	if !posted.Equal(gp.Amount) {
		return nil, errors.New("booking payment allocations do not match the verified Curlec amount")
	}
	gp.StayID = &units[0].Stay.ID
	gp.Status, gp.GatewayPaymentID, gp.GatewayPayload = models.GatewayPaymentPaid, core.TrimOptional(&ref), &raw
	return payments, model.Save(ctx, gp)
}

func postCurlecStayPayment(ctx context.Context, prop *models.Property, stay models.Stay, amount numeric.Decimal, orderID, ref, key string) (PaymentResult, error) {
	if result, ok, err := findRecordedPayment(ctx, prop.ID, stay.ID, key); err != nil || ok {
		return result, err
	}
	folio, err := FindOrCreateFolio(ctx, prop, &stay)
	if err != nil {
		return PaymentResult{}, err
	}
	quote := PaymentQuoteResult{BillAmount: amount, TotalToCollect: amount}
	return writePaymentLedger(ctx, prop, nil, folio, stay.ID, nil, models.PaymentOnline, "Online (Curlec)", quote, RecordPaymentInput{
		Purpose: models.PurposeAdvance, Amount: amount, Reference: core.TrimOptional(&ref), IdempotencyKey: orderID,
	}, prop.BusinessDate, key)
}
