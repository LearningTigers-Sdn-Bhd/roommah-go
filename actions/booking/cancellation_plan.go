package booking

import (
	"context"
	"encoding/json"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

type cancellationLine struct {
	BookingCancellation
	stay         models.Stay
	paymentID    int64
	feeBeforeTax numeric.Decimal
	feeTaxes     []models.Tax
}

type cancellationPlan struct {
	BookingCancellation
	gateway     models.GatewayPayment
	lines       []cancellationLine
	allocations []ledger.RefundAllocation
}

type BookingUnitSummary struct {
	UnitType string `json:"unit_type"`
	Status   string `json:"status"`
}

func SummarizeDirectBookingUnits(ctx context.Context, hold models.BookingHold) ([]BookingUnitSummary, error) {
	units, err := loadConfirmedBookingUnits(ctx, hold, false)
	if err != nil {
		return nil, err
	}
	summary := make([]BookingUnitSummary, 0, len(units))
	for _, unit := range units {
		kind, err := model.Query[models.UnitType]().WhereEq("property_id", hold.PropertyID).WhereEq("id", unit.Stay.UnitTypeID).First(ctx)
		if err != nil {
			return nil, err
		}
		summary = append(summary, BookingUnitSummary{UnitType: kind.Name, Status: unit.Stay.Status.Label()})
	}
	return summary, nil
}

func loadConfirmedBookingUnits(ctx context.Context, hold models.BookingHold, lock bool) ([]confirmedBookingUnit, error) {
	extra, err := loadBookingUnits(ctx, hold)
	if err != nil {
		return nil, err
	}
	units := make([]confirmedBookingUnit, len(extra)+1)
	for i := range units {
		line, deposit := bookingUnitSnapshot(hold, extra, i)
		if line.StayID == nil {
			return nil, ErrBookingContactProperty
		}
		var stay models.Stay
		if lock {
			stay, err = ledger.LockStay(ctx, hold.PropertyID, *line.StayID)
		} else {
			stay, err = model.Query[models.Stay]().WhereEq("property_id", hold.PropertyID).WhereEq("id", *line.StayID).First(ctx)
		}
		if err != nil {
			return nil, err
		}
		units[i] = confirmedBookingUnit{Stay: stay, Deposit: deposit, AcceptedNights: line.AcceptedNights}
	}
	return units, nil
}

func PreviewBookingCancellation(ctx context.Context, prop *models.Property, hold models.BookingHold, _ models.Stay) (BookingCancellation, error) {
	units, err := loadConfirmedBookingUnits(ctx, hold, false)
	if err != nil {
		return BookingCancellation{}, err
	}
	plan, err := planBookingCancellation(ctx, prop, hold, units)
	return plan.BookingCancellation, err
}

func planBookingCancellation(ctx context.Context, prop *models.Property, hold models.BookingHold, units []confirmedBookingUnit) (cancellationPlan, error) {
	var plan cancellationPlan
	notice := bookingToday(ctx, prop.ID).DaysUntil(hold.ArrivalDate)
	if notice < 1 {
		return plan, ErrBookingContactProperty
	}
	if hold.DueNow.Sign() > 0 {
		gateway, err := model.Query[models.GatewayPayment]().WhereEq("property_id", prop.ID).
			WhereEq("booking_hold_id", hold.ID).WhereEq("status", models.GatewayPaymentPaid).First(ctx)
		if err != nil {
			return plan, err
		}
		plan.gateway = gateway
	}
	var policy *BookingPolicy
	if hold.CancellationPolicyID != nil {
		var err error
		policy, err = loadBookingPolicy(ctx, prop.ID, hold.CancellationPolicyID)
		if err != nil {
			return plan, err
		}
	}
	for _, unit := range units {
		if unit.Stay.Status == models.StayCancelled {
			continue
		}
		if unit.Stay.Status != models.StayConfirmed {
			return plan, ErrBookingContactProperty
		}
		line, err := planCancellationLine(ctx, prop, hold, unit, policy, notice, plan.gateway)
		if err != nil {
			return plan, err
		}
		plan.lines = append(plan.lines, line)
		plan.Fee = plan.Fee.Add(line.Fee)
		plan.Refund = plan.Refund.Add(line.Refund)
		if line.Refund.Sign() > 0 {
			plan.allocations = append(plan.allocations, ledger.RefundAllocation{PaymentID: line.paymentID, Amount: line.Refund})
		}
	}
	if len(plan.lines) == 0 {
		return plan, ErrBookingAlreadyCancelled
	}
	plan.Fee, plan.Refund = plan.Fee.Round(2), plan.Refund.Round(2)
	return plan, nil
}

func planCancellationLine(ctx context.Context, prop *models.Property, hold models.BookingHold, unit confirmedBookingUnit, policy *BookingPolicy, notice int, gateway models.GatewayPayment) (cancellationLine, error) {
	line := cancellationLine{stay: unit.Stay}
	var available numeric.Decimal
	if unit.Deposit.Sign() > 0 {
		pay, err := db.SelectOne[models.Payment](ctx, `
			select p.* from payments p join folios f on f.id = p.folio_id and f.property_id = p.property_id
			where p.property_id = ? and f.stay_id = ? and p.reference = ? and p.method = 'online' and p.refund_of_id is null
		`, prop.ID, unit.Stay.ID, gateway.GatewayPaymentID)
		if err != nil {
			return line, err
		}
		line.paymentID = pay.ID
		available, err = ledger.RemainingRefundableAmountTx(ctx, pay)
		if err != nil {
			return line, err
		}
	}
	if err := priceCancellationLine(ctx, prop, hold, unit, policy, notice, &line); err != nil {
		return line, err
	}
	if line.Fee.Cmp(available) > 0 {
		return line, ErrBookingContactProperty
	}
	line.Refund = available.Sub(line.Fee).Round(2)
	return line, nil
}

func priceCancellationLine(ctx context.Context, prop *models.Property, hold models.BookingHold, unit confirmedBookingUnit, policy *BookingPolicy, notice int, line *cancellationLine) error {
	var quote inventory.StayQuote
	if unit.AcceptedNights != nil {
		if err := json.Unmarshal([]byte(*unit.AcceptedNights), &quote); err != nil {
			return err
		}
	} else if policy != nil || hold.CancellationPercent.Sign() > 0 {
		return ErrBookingContactProperty
	}
	fee, err := bookingPolicyFee(policy, hold, quote, notice)
	if err != nil || fee.Sign() == 0 {
		return err
	}
	taxes, err := ledger.CancellationFeeTaxes(ctx, prop, unit.Stay)
	if err != nil {
		return err
	}
	line.feeBeforeTax = fee
	line.feeTaxes = make([]models.Tax, 0, len(taxes))
	for _, tax := range taxes {
		if !tax.CollectAtCheckIn {
			line.feeTaxes = append(line.feeTaxes, tax)
		}
	}
	total, err := access.CalculateTaxes(fee, 1, line.feeTaxes)
	if errors.Is(err, access.ErrInclusiveTaxExceedsAmount) {
		return ErrBookingContactProperty
	}
	line.Fee = total.Gross
	return err
}
