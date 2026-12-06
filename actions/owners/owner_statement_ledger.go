package owners

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type ledgerNightRevenueRow struct {
	NightID  int64           `db:"night_id"`
	Amount   numeric.Decimal `db:"amount"`
	OTAPct   numeric.Decimal `db:"ota_pct"`
	IsPosted bool            `db:"is_posted"`
}

func computeUnitWindowRevenue(
	ctx context.Context,
	propertyID, unitID int64,
	from, to date.Date,
	base models.OwnerRevenueBase,
	forecastMode bool,
) (int, int64, int64, int64, error) {
	rows, err := loadPostedUnitNightRevenue(ctx, propertyID, unitID, from, to)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	if forecastMode {
		unposted, err := loadUnpostedUnitNightRevenue(ctx, propertyID, unitID, from, to)
		if err != nil {
			return 0, 0, 0, 0, err
		}
		rows = append(rows, unposted...)
	}
	nightsCount, grossCents, otaCommCents, revCents := aggregateUnitRevenue(rows, base)
	return nightsCount, grossCents, otaCommCents, revCents, nil
}

func loadPostedUnitNightRevenue(ctx context.Context, propertyID, unitID int64, from, to date.Date) ([]ledgerNightRevenueRow, error) {
	return db.Select[ledgerNightRevenueRow](ctx, `
		select sn.id as night_id,
		       coalesce(sum(fl.amount), 0) as amount,
		       coalesce(case when bs.type = 'ota' then bs.ota_commission_percent else 0 end, 0) as ota_pct,
		       exists(
		           select 1 from folio_lines live
		           where live.folio_id = f.id and live.kind = 'charge'
		             and live.source_type = 'stay_night' and live.source_id = sn.id
		             and live.reversal_of_id is null
		             and not exists (select 1 from folio_lines rev where rev.reversal_of_id = live.id)
		       ) as is_posted
		from folio_lines fl
		join folios f on f.id = fl.folio_id
		join stay_nights sn on sn.id = fl.source_id
		join stays s on s.id = sn.stay_id and s.free_stay_kind = 'standard'
		left join booking_sources bs on bs.id = s.booking_source_id and bs.property_id = s.property_id
		where f.property_id = ? and f.status <> 'voided'
		  and fl.kind = 'charge' and fl.source_type = 'stay_night'
		  and sn.unit_id = ? and sn.date >= ? and sn.date <= ?
		group by sn.id, f.id, bs.type, bs.ota_commission_percent
	`, propertyID, unitID, from, to)
}

func loadUnpostedUnitNightRevenue(ctx context.Context, propertyID, unitID int64, from, to date.Date) ([]ledgerNightRevenueRow, error) {
	return db.Select[ledgerNightRevenueRow](ctx, `
		select sn.id as night_id,
		       sn.amount as amount,
		       coalesce(case when bs.type = 'ota' then bs.ota_commission_percent else 0 end, 0) as ota_pct,
		       true as is_posted
		from stay_nights sn
		join stays s on s.id = sn.stay_id and s.free_stay_kind = 'standard'
		left join booking_sources bs on bs.id = s.booking_source_id and bs.property_id = s.property_id
		where s.property_id = ?
		  and s.status in ('confirmed', 'checked_in', 'checked_out')
		  and sn.unit_id = ? and sn.date >= ? and sn.date <= ?
		  and not exists (
		      select 1 from folio_lines fl
		      join folios f on f.id = fl.folio_id
		      where f.status <> 'voided' and fl.kind = 'charge'
		        and fl.source_type = 'stay_night' and fl.source_id = sn.id
		  )
	`, propertyID, unitID, from, to)
}

func aggregateUnitRevenue(rows []ledgerNightRevenueRow, base models.OwnerRevenueBase) (int, int64, int64, int64) {
	hundred := numeric.FromInt(100)
	grossSum := numeric.MustParse("0.00")
	netSum := numeric.MustParse("0.00")
	nightsCount := 0

	for _, r := range rows {
		if r.IsPosted {
			nightsCount++
		}
		grossSum = grossSum.Add(r.Amount)
		if base == models.RevenueBaseAfterOTA && r.OTAPct.Sign() > 0 {
			factor := hundred.Sub(r.OTAPct)
			netSum = netSum.Add(r.Amount.Mul(factor).Div(hundred, 6))
		} else {
			netSum = netSum.Add(r.Amount)
		}
	}

	grossCents := core.DecimalToCents(grossSum.Round(2))
	revCents := core.DecimalToCents(netSum.Round(2))
	otaCommCents := grossCents - revCents
	return nightsCount, grossCents, otaCommCents, revCents
}

func summarizeOwnerCalculation(
	ctx context.Context,
	propertyID int64,
	firstDay, lastDay date.Date,
	base models.OwnerRevenueBase,
	forecastMode bool,
	ownerPeriods []models.UnitOwnershipPeriod,
	lines []StatementLineFigures,
) (OwnerStatementCalculation, error) {
	var revCents, otaCents, costCents, ownerCents, feeCents int64
	for _, l := range lines {
		revCents += core.DecimalToCents(l.Revenue)
		otaCents += core.DecimalToCents(l.OTACommission)
		costCents += core.DecimalToCents(l.CostsTotal)
		ownerCents += core.DecimalToCents(l.OwnerAmount)
		feeCents += core.DecimalToCents(l.ManagementFeeAmount)
	}
	netCents := revCents - costCents

	payDec := numeric.MustParse("0.00")
	refDec := numeric.MustParse("0.00")
	if !forecastMode && len(ownerPeriods) > 0 {
		var err error
		payDec, refDec, err = loadOwnerLedgerCashSummary(ctx, propertyID, ownerPeriods, firstDay, lastDay)
		if err != nil {
			return OwnerStatementCalculation{}, err
		}
	}

	return OwnerStatementCalculation{
		Month:               firstDay,
		RevenueBase:         base,
		Lines:               lines,
		TotalRevenue:        core.CentsToDecimal(revCents),
		OTACommissionTotal:  core.CentsToDecimal(otaCents),
		TotalCosts:          core.CentsToDecimal(costCents),
		TotalNet:            core.CentsToDecimal(netCents),
		OwnerAmount:         core.CentsToDecimal(ownerCents),
		ManagementFeeAmount: core.CentsToDecimal(feeCents),
		LedgerPaymentsTotal: payDec.Round(2),
		LedgerRefundsTotal:  refDec.Round(2),
	}, nil
}

func loadOwnerLedgerCashSummary(ctx context.Context, propertyID int64, periods []models.UnitOwnershipPeriod, firstDay, lastDay date.Date) (numeric.Decimal, numeric.Decimal, error) {
	unitIDs := make([]int64, 0, len(periods))
	seen := map[int64]bool{}
	for _, p := range periods {
		if !seen[p.UnitID] {
			seen[p.UnitID] = true
			unitIDs = append(unitIDs, p.UnitID)
		}
	}
	type cashRow struct {
		Kind   models.TransactionKind `db:"kind"`
		Amount numeric.Decimal        `db:"amount"`
	}
	rows, err := db.Select[cashRow](ctx, `
		select fl.kind, coalesce(sum(fl.amount), 0) as amount
		from folio_lines fl
		join folios f on f.id = fl.folio_id
		join stays s on s.id = f.stay_id
		where f.property_id = ? and f.status <> 'voided'
		  and fl.kind in ('payment', 'refund')
		  and fl.posting_date >= ? and fl.posting_date <= ?
		  and s.unit_id = any(?)
		group by fl.kind
	`, propertyID, firstDay, lastDay, unitIDs)
	if err != nil {
		return numeric.MustParse("0.00"), numeric.MustParse("0.00"), err
	}
	pay := numeric.MustParse("0.00")
	ref := numeric.MustParse("0.00")
	for _, r := range rows {
		if r.Kind == models.TransactionPayment {
			pay = r.Amount.Abs().Round(2)
		} else if r.Kind == models.TransactionRefund {
			ref = r.Amount.Abs().Round(2)
		}
	}
	return pay, ref, nil
}
