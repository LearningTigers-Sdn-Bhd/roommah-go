package ledger

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/models"
)

// CalculateBookingPolicyFee evaluates a saved BookingCancellationPolicy and its descending days_before steps.
// Returns (feeBeforeTax, withinFreeWindow, err).
func CalculateBookingPolicyFee(policy models.BookingCancellationPolicy, steps []models.BookingCancellationStep, total, firstNight numeric.Decimal, notice int) (numeric.Decimal, bool, error) {
	if policy.Mode == models.BookingCancellationFree {
		return numeric.FromInt(0).Round(2), true, nil
	}
	if len(steps) == 0 {
		return numeric.Decimal{}, false, fmt.Errorf("cancellation policy %d has no fee steps", policy.ID)
	}
	step := steps[len(steps)-1]
	for _, candidate := range steps {
		if notice >= candidate.DaysBefore {
			step = candidate
			break
		}
	}
	if step.Value.IsZero() {
		return numeric.FromInt(0).Round(2), true, nil
	}
	if policy.Mode == models.BookingCancellationFixed {
		return step.Value.Round(2), false, nil
	}
	base := total
	if policy.Basis == models.BookingCancellationFirstNight && firstNight.Sign() > 0 {
		base = firstNight
	}
	return base.Mul(step.Value).Div(numeric.FromInt(100), 2).Round(2), false, nil
}

// CalculateUnitRevenuePolicyFee evaluates a property's UnitRevenuePolicy against the relevant stay nights.
func CalculateUnitRevenuePolicyFee(policy models.UnitRevenuePolicy, nights []models.StayNight) numeric.Decimal {
	zero := numeric.FromInt(0).Round(2)
	switch policy.ChargeType {
	case models.PolicyFree:
		return zero
	case models.PolicyFixed:
		return policy.ChargeValue.Round(2)
	case models.PolicyPercent:
		total := sumStayNights(nights)
		return total.Mul(policy.ChargeValue).Div(numeric.FromInt(100), 2).Round(2)
	case models.PolicyNights:
		count, _ := strconv.Atoi(policy.ChargeValue.Round(0).String())
		if count <= 0 {
			return zero
		}
		if count > len(nights) {
			count = len(nights)
		}
		return sumStayNights(nights[:count]).Round(2)
	default:
		return zero
	}
}

func sumStayNights(nights []models.StayNight) numeric.Decimal {
	total := numeric.FromInt(0).Round(2)
	for _, n := range nights {
		total = total.Add(n.Amount)
	}
	return total.Round(2)
}

// StayCancellationFee calculates the pre-tax cancellation fee for a stay using its booking hold policy (if any),
// then the active booking cancellation policy, then the property's unit_revenue_policies cancellation rule.
func StayCancellationFee(ctx context.Context, prop *models.Property, stay models.Stay) (numeric.Decimal, bool, error) {
	nights, err := policyStayAmounts(ctx, stay)
	if err != nil {
		return numeric.Decimal{}, false, err
	}
	total := sumStayNights(nights)
	var firstNight numeric.Decimal
	if len(nights) > 0 {
		firstNight = nights[0].Amount
	}
	notice := prop.BusinessDate.DaysUntil(stay.ArrivalDate)
	if fee, free, ok, err := bookingHoldCancellationFee(ctx, prop.ID, stay.ID, total, firstNight, notice); err != nil || ok {
		return fee, free, err
	}
	activePolicy, err := model.Query[models.BookingCancellationPolicy]().WhereEq("property_id", prop.ID).WhereEq("active", true).First(ctx)
	if err == nil {
		steps, err := model.Query[models.BookingCancellationStep]().WhereEq("policy_id", activePolicy.ID).OrderByDesc("days_before").Get(ctx)
		if err != nil {
			return numeric.Decimal{}, false, err
		}
		return CalculateBookingPolicyFee(activePolicy, steps, total, firstNight, notice)
	}
	if !db.IsNotFound(err) {
		return numeric.Decimal{}, false, err
	}
	revPolicy, err := model.Query[models.UnitRevenuePolicy]().WhereEq("property_id", prop.ID).WhereEq("policy_type", models.PolicyCancellation).First(ctx)
	if db.IsNotFound(err) {
		return numeric.FromInt(0).Round(2), true, nil
	}
	if err != nil {
		return numeric.Decimal{}, false, err
	}
	fee := CalculateUnitRevenuePolicyFee(revPolicy, nights)
	return fee, fee.IsZero(), nil
}

func bookingHoldCancellationFee(ctx context.Context, propertyID, stayID int64, total, firstNight numeric.Decimal, notice int) (numeric.Decimal, bool, bool, error) {
	hold, err := db.SelectOne[models.BookingHold](ctx, `
		select h.* from booking_holds h
		where h.property_id = ? and (h.stay_id = ? or exists(
			select 1 from booking_hold_units u where u.booking_hold_id = h.id and u.property_id = h.property_id and u.stay_id = ?))
		order by h.id desc limit 1
	`, propertyID, stayID, stayID)
	if db.IsNotFound(err) {
		return numeric.Decimal{}, false, false, nil
	}
	if err != nil {
		return numeric.Decimal{}, false, false, err
	}
	if hold.CancellationPolicyID != nil {
		policy, err := model.Query[models.BookingCancellationPolicy]().WhereEq("property_id", propertyID).WhereEq("id", *hold.CancellationPolicyID).First(ctx)
		if err != nil {
			return numeric.Decimal{}, false, false, err
		}
		steps, err := model.Query[models.BookingCancellationStep]().WhereEq("policy_id", policy.ID).OrderByDesc("days_before").Get(ctx)
		if err != nil {
			return numeric.Decimal{}, false, false, err
		}
		fee, free, err := CalculateBookingPolicyFee(policy, steps, total, firstNight, notice)
		return fee, free, true, err
	}
	if notice >= hold.CancellationDays {
		return numeric.FromInt(0).Round(2), true, true, nil
	}
	fee := total.Mul(hold.CancellationPercent).Div(numeric.FromInt(100), 2).Round(2)
	return fee, fee.IsZero(), true, nil
}

// StayNoShowFee calculates the pre-tax no-show fee from the property's no_show unit revenue policy.
func StayNoShowFee(ctx context.Context, propertyID, stayID int64) (numeric.Decimal, error) {
	policy, err := model.Query[models.UnitRevenuePolicy]().WhereEq("property_id", propertyID).WhereEq("policy_type", models.PolicyNoShow).First(ctx)
	if db.IsNotFound(err) {
		return numeric.FromInt(0).Round(2), nil
	}
	if err != nil {
		return numeric.Decimal{}, err
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", propertyID).WhereEq("id", stayID).First(ctx)
	if err != nil {
		return numeric.Decimal{}, err
	}
	nights, err := policyStayAmounts(ctx, stay)
	if err != nil {
		return numeric.Decimal{}, err
	}
	return CalculateUnitRevenuePolicyFee(policy, nights), nil
}

func policyStayAmounts(ctx context.Context, stay models.Stay) ([]models.StayNight, error) {
	if stay.DayUseAmount != nil {
		return []models.StayNight{{Amount: *stay.DayUseAmount}}, nil
	}
	return model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(ctx)
}

// StayEarlyDepartureFee calculates the pre-tax early departure fee on unused nights (date >= newDeparture).
// On a package plan, the unused package nights are the fee regardless of the property's policy.
func StayEarlyDepartureFee(ctx context.Context, propertyID, stayID int64, newDeparture date.Date) (numeric.Decimal, error) {
	stay, err := model.Query[models.Stay]().WhereEq("property_id", propertyID).WhereEq("id", stayID).With("rate_plan").First(ctx)
	if err != nil {
		return numeric.Decimal{}, err
	}
	unused, err := db.Select[models.StayNight](ctx, "select * from stay_nights where stay_id = ? and date >= ? order by date asc", stay.ID, newDeparture)
	if err != nil {
		return numeric.Decimal{}, err
	}
	if len(unused) == 0 {
		return numeric.FromInt(0).Round(2), nil
	}
	if stay.RatePlan != nil && stay.RatePlan.IsPackage() {
		var pkgUnused []models.StayNight
		for _, n := range unused {
			if n.RatePlanID == stay.RatePlanID {
				pkgUnused = append(pkgUnused, n)
			}
		}
		return sumStayNights(pkgUnused), nil
	}
	policy, err := model.Query[models.UnitRevenuePolicy]().WhereEq("property_id", propertyID).WhereEq("policy_type", models.PolicyEarlyDeparture).First(ctx)
	if db.IsNotFound(err) {
		return numeric.FromInt(0).Round(2), nil
	}
	if err != nil {
		return numeric.Decimal{}, err
	}
	return CalculateUnitRevenuePolicyFee(policy, unused), nil
}

// PostUnitPolicyFeeTx posts a cancellation, no-show, or early-departure policy fee and its tax children onto the stay's routed folio.
func PostUnitPolicyFeeTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, systemKey, description, keyPrefix string, fee numeric.Decimal) (models.Folio, models.FolioLine, numeric.Decimal, error) {
	taxes, err := PolicyFeeTaxes(ctx, prop, stay, systemKey)
	if err != nil {
		return models.Folio{}, models.FolioLine{}, numeric.Decimal{}, err
	}
	taxRes, err := access.CalculateTaxes(fee, 1, taxes)
	if err != nil {
		return models.Folio{}, models.FolioLine{}, numeric.Decimal{}, err
	}
	codeID, err := db.SelectOne[int64](ctx, "select id from transaction_codes where property_id = ? and system_key = ?", prop.ID, systemKey)
	key := chargeRoutingKey{Category: models.CatUnit}
	if err == nil {
		key.CodeID = &codeID
	} else if !db.IsNotFound(err) {
		return models.Folio{}, models.FolioLine{}, numeric.Decimal{}, err
	}
	folio, err := targetFolioForCharge(ctx, prop, stay, key)
	if err != nil {
		return models.Folio{}, models.FolioLine{}, numeric.Decimal{}, err
	}
	if folio.Status != models.FolioOpen {
		return models.Folio{}, models.FolioLine{}, numeric.Decimal{}, ErrFolioNotOpen
	}
	prior, err := db.SelectOne[int](ctx, "select count(*) from folio_lines where idempotency_key like ? and parent_line_id is null", fmt.Sprintf("%s:%d:%%", keyPrefix, stay.ID))
	if err != nil {
		return models.Folio{}, models.FolioLine{}, numeric.Decimal{}, err
	}
	lineKey := fmt.Sprintf("%s:%d:%d", keyPrefix, stay.ID, prior+1)
	charge := models.FolioLine{
		FolioID: folio.ID, Kind: models.TransactionCharge, Description: description,
		Quantity: 1, UnitAmount: fee.Round(2), Amount: taxRes.Net.Round(2),
		PostingDate: prop.BusinessDate, ServiceDate: prop.BusinessDate,
		SourceType: new("stay"), SourceID: new(stay.ID), IdempotencyKey: lineKey, UserID: actorID(actor),
	}
	if err := model.Create(ctx, &charge); err != nil {
		return models.Folio{}, models.FolioLine{}, numeric.Decimal{}, err
	}
	for _, comp := range taxRes.Taxes {
		taxLine := models.FolioLine{
			FolioID: folio.ID, TaxID: new(comp.TaxID), Kind: models.TransactionTax, Description: comp.Name,
			Quantity: 1, UnitAmount: comp.Amount.Round(2), Amount: comp.Amount.Round(2),
			PostingDate: prop.BusinessDate, ServiceDate: prop.BusinessDate,
			ParentLineID: new(charge.ID), IdempotencyKey: fmt.Sprintf("%s:tax:%d", lineKey, comp.TaxID), UserID: actorID(actor),
		}
		if err := model.Create(ctx, &taxLine); err != nil {
			return models.Folio{}, models.FolioLine{}, numeric.Decimal{}, err
		}
	}
	return folio, charge, taxRes.Gross.Round(2), nil
}
