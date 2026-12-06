package owners

import (
	"context"
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type StatementCostSnapshotItem struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Amount   string `json:"amount"`
}

type StatementLineFigures struct {
	FreeStayKind         models.FreeStayKind         `json:"freeStayKind,omitempty"`
	PeriodID             int64                       `json:"periodId"`
	UnitID               int64                       `json:"unitId"`
	UnitName             string                      `json:"unitName"`
	UnitTypeName         string                      `json:"unitTypeName"`
	OwnedFrom            string                      `json:"ownedFrom"`
	OwnedTo              string                      `json:"ownedTo"`
	Nights               int                         `json:"nights"`
	GrossRevenue         numeric.Decimal             `json:"grossRevenue"`
	OTACommission        numeric.Decimal             `json:"otaCommission"`
	Revenue              numeric.Decimal             `json:"revenue"`
	Costs                []StatementCostSnapshotItem `json:"costs"`
	CostsTotal           numeric.Decimal             `json:"costsTotal"`
	Net                  numeric.Decimal             `json:"net"`
	ManagementFeePercent numeric.Decimal             `json:"managementFeePercent"`
	OwnershipSharePct    numeric.Decimal             `json:"ownershipSharePercent"`
	OwnerAmount          numeric.Decimal             `json:"ownerAmount"`
	ManagementFeeAmount  numeric.Decimal             `json:"managementFeeAmount"`
}

type OwnerStatementCalculation struct {
	Month               date.Date               `json:"month"`
	RevenueBase         models.OwnerRevenueBase `json:"revenueBase"`
	Lines               []StatementLineFigures  `json:"lines"`
	TotalRevenue        numeric.Decimal         `json:"totalRevenue"`
	OTACommissionTotal  numeric.Decimal         `json:"otaCommissionTotal"`
	TotalCosts          numeric.Decimal         `json:"totalCosts"`
	TotalNet            numeric.Decimal         `json:"totalNet"`
	OwnerAmount         numeric.Decimal         `json:"ownerAmount"`
	ManagementFeeAmount numeric.Decimal         `json:"managementFeeAmount"`
	LedgerPaymentsTotal numeric.Decimal         `json:"ledgerPaymentsTotal"`
	LedgerRefundsTotal  numeric.Decimal         `json:"ledgerRefundsTotal"`
}

type ForecastMonthView struct {
	Month       string `json:"month"`
	Label       string `json:"label"`
	Nights      int    `json:"nights"`
	Revenue     string `json:"revenue"`
	Costs       string `json:"costs"`
	Net         string `json:"net"`
	OwnerAmount string `json:"ownerAmount"`
}

func CalculateOwnerStatement(ctx context.Context, prop *models.Property, ownerID int64, month date.Date, mctx *CostMonthContext) (OwnerStatementCalculation, error) {
	return calculateOwnerMonth(ctx, prop, ownerID, month, mctx, false)
}

func CalculateOwnerForecast(ctx context.Context, prop *models.Property, ownerID int64, fromMonth date.Date, months int) ([]ForecastMonthView, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return nil, err
	}
	first := core.MonthStart(fromMonth)
	out := make([]ForecastMonthView, 0, months)
	for offset := 0; offset < months; offset++ {
		m := first.AddMonths(offset)
		mctx, err := PrepareCostMonthContext(ctx, prop.ID, m, setting.OwnerRevenueBase, true)
		if err != nil {
			return nil, err
		}
		calc, err := calculateOwnerMonth(ctx, prop, ownerID, m, &mctx, true)
		if err != nil {
			return nil, err
		}
		nights := 0
		for _, l := range calc.Lines {
			nights += l.Nights
		}
		out = append(out, ForecastMonthView{
			Month:       m.Format("2006-01"),
			Label:       m.Format("Jan 2006"),
			Nights:      nights,
			Revenue:     calc.TotalRevenue.Round(2).String(),
			Costs:       calc.TotalCosts.Round(2).String(),
			Net:         calc.TotalNet.Round(2).String(),
			OwnerAmount: calc.OwnerAmount.Round(2).String(),
		})
	}
	return out, nil
}

func calculateOwnerMonth(
	ctx context.Context,
	prop *models.Property,
	ownerID int64,
	month date.Date,
	mctx *CostMonthContext,
	forecastMode bool,
) (OwnerStatementCalculation, error) {
	firstDay := core.MonthStart(month)
	lastDay := monthEnd(firstDay)
	if mctx == nil {
		setting, err := core.EnsurePropertySettings(ctx, prop.ID)
		if err != nil {
			return OwnerStatementCalculation{}, err
		}
		prepared, err := PrepareCostMonthContext(ctx, prop.ID, firstDay, setting.OwnerRevenueBase, forecastMode)
		if err != nil {
			return OwnerStatementCalculation{}, err
		}
		mctx = &prepared
	}

	allPeriods, sharesByPeriod, unitMeta, err := loadPropertyPeriodsForMonth(ctx, prop.ID, firstDay, lastDay)
	if err != nil {
		return OwnerStatementCalculation{}, err
	}

	periodsByUnit, ownerPeriods := splitPeriodsForMonth(allPeriods, sharesByPeriod, ownerID, firstDay, lastDay)
	costsByPeriod := AllocateCostsToPeriods(*mctx, periodsByUnit)
	lines, err := buildOwnerStatementLines(ctx, prop.ID, ownerID, firstDay, lastDay, mctx.Base, forecastMode, ownerPeriods, sharesByPeriod, unitMeta, costsByPeriod)
	if err != nil {
		return OwnerStatementCalculation{}, err
	}

	freeLines, err := freeStayLines(ctx, prop.ID, ownerID, firstDay, lastDay, forecastMode, sharesByPeriod, unitMeta)
	if err != nil {
		return OwnerStatementCalculation{}, err
	}
	return summarizeOwnerCalculation(ctx, prop.ID, firstDay, lastDay, mctx.Base, forecastMode, ownerPeriods, append(lines, freeLines...))
}

func splitPeriodsForMonth(
	allPeriods []models.UnitOwnershipPeriod,
	sharesByPeriod map[int64][]models.UnitOwnershipShare,
	ownerID int64,
	firstDay, lastDay date.Date,
) (map[int64][]PeriodDayWindow, []models.UnitOwnershipPeriod) {
	periodsByUnit := map[int64][]PeriodDayWindow{}
	ownerPeriods := make([]models.UnitOwnershipPeriod, 0)
	for _, p := range allPeriods {
		from := core.MaxDate(firstDay, p.StartsOn)
		to := lastDay
		if p.EndsOn != nil && p.EndsOn.Before(to) {
			to = *p.EndsOn
		}
		if from.After(to) {
			continue
		}
		periodsByUnit[p.UnitID] = append(periodsByUnit[p.UnitID], PeriodDayWindow{
			PeriodID: p.ID, UnitID: p.UnitID, From: from, To: to, HeldDays: int64(from.DaysUntil(to) + 1),
		})
		for _, sh := range sharesByPeriod[p.ID] {
			if sh.UnitOwnerID == ownerID {
				ownerPeriods = append(ownerPeriods, p)
				break
			}
		}
	}
	return periodsByUnit, ownerPeriods
}

type unitMetaInfo struct {
	Name         string
	UnitTypeName string
}

func loadPropertyPeriodsForMonth(
	ctx context.Context,
	propertyID int64,
	firstDay, lastDay date.Date,
) ([]models.UnitOwnershipPeriod, map[int64][]models.UnitOwnershipShare, map[int64]unitMetaInfo, error) {
	periods, err := db.Select[models.UnitOwnershipPeriod](ctx, `
		select * from unit_ownership_periods
		where property_id = ? and starts_on <= ? and (ends_on is null or ends_on >= ?)
		order by unit_id asc, starts_on asc, id asc
	`, propertyID, lastDay, firstDay)
	if err != nil {
		return nil, nil, nil, err
	}
	shares, err := model.Query[models.UnitOwnershipShare]().WhereEq("property_id", propertyID).OrderBy("unit_owner_id").Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	sharesByPeriod := map[int64][]models.UnitOwnershipShare{}
	for _, sh := range shares {
		sharesByPeriod[sh.PeriodID] = append(sharesByPeriod[sh.PeriodID], sh)
	}

	units, err := model.Query[models.Unit]().WhereEq("property_id", propertyID).With("unit_type").Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	meta := make(map[int64]unitMetaInfo, len(units))
	for _, u := range units {
		ut := ""
		if u.UnitType != nil {
			ut = u.UnitType.Name
		}
		meta[u.ID] = unitMetaInfo{Name: u.Name, UnitTypeName: ut}
	}
	return periods, sharesByPeriod, meta, nil
}

func buildOwnerStatementLines(
	ctx context.Context,
	propertyID, ownerID int64,
	firstDay, lastDay date.Date,
	base models.OwnerRevenueBase,
	forecastMode bool,
	ownerPeriods []models.UnitOwnershipPeriod,
	sharesByPeriod map[int64][]models.UnitOwnershipShare,
	unitMeta map[int64]unitMetaInfo,
	costsByPeriod map[int64][]AllocatedCostLine,
) ([]StatementLineFigures, error) {
	lines := make([]StatementLineFigures, 0, len(ownerPeriods))
	for _, p := range ownerPeriods {
		from := core.MaxDate(firstDay, p.StartsOn)
		to := lastDay
		if p.EndsOn != nil && p.EndsOn.Before(to) {
			to = *p.EndsOn
		}
		nightsCount, grossCents, otaCommCents, netRevCents, err := computeUnitWindowRevenue(ctx, propertyID, p.UnitID, from, to, base, forecastMode)
		if err != nil {
			return nil, err
		}
		line := assembleOwnerPeriodLine(p, ownerID, from, to, nightsCount, grossCents, otaCommCents, netRevCents, sharesByPeriod[p.ID], unitMeta[p.UnitID], costsByPeriod[p.ID])
		lines = append(lines, line)
	}
	sort.Slice(lines, func(i, j int) bool {
		if lines[i].UnitName != lines[j].UnitName {
			return lines[i].UnitName < lines[j].UnitName
		}
		return lines[i].OwnedFrom < lines[j].OwnedFrom
	})
	return lines, nil
}

func assembleOwnerPeriodLine(
	p models.UnitOwnershipPeriod,
	ownerID int64,
	from, to date.Date,
	nightsCount int,
	unitGrossCents, unitOTACommCents, unitRevCents int64,
	periodShares []models.UnitOwnershipShare,
	meta unitMetaInfo,
	periodCosts []AllocatedCostLine,
) StatementLineFigures {
	weights := make([]core.WeightBucket, 0, len(periodShares))
	var ownerSharePct numeric.Decimal
	for _, sh := range periodShares {
		weights = append(weights, core.WeightBucket{ID: sh.UnitOwnerID, Weight: core.PercentToBasisPoints(sh.SharePercent)})
		if sh.UnitOwnerID == ownerID {
			ownerSharePct = sh.SharePercent.Round(2)
		}
	}

	var unitCostsTotal, ownerCostsTotal int64
	ownerCosts := make([]StatementCostSnapshotItem, 0, len(periodCosts))
	for _, c := range periodCosts {
		unitCostsTotal += c.Cents
		part := core.AllocateCentsLargestRemainder(c.Cents, weights)[ownerID]
		ownerCostsTotal += part
		ownerCosts = append(ownerCosts, StatementCostSnapshotItem{
			Name:     c.Name,
			Category: string(c.Category),
			Amount:   core.CentsToDecimal(part).String(),
		})
	}

	unitNetCents := unitRevCents - unitCostsTotal
	ownerRatioPct := p.OwnerPayoutRatioPercent()
	unitOwnersPoolCents := core.DecimalToCents(core.CentsToDecimal(unitNetCents).Mul(ownerRatioPct).Div(numeric.FromInt(100), 2))

	ownerGrossCents := core.AllocateCentsLargestRemainder(unitGrossCents, weights)[ownerID]
	ownerOTACommCents := core.AllocateCentsLargestRemainder(unitOTACommCents, weights)[ownerID]
	ownerRevCents := core.AllocateCentsLargestRemainder(unitRevCents, weights)[ownerID]
	ownerNetCents := ownerRevCents - ownerCostsTotal
	ownerAmountCents := core.AllocateCentsLargestRemainder(unitOwnersPoolCents, weights)[ownerID]
	ownerFeeCents := ownerNetCents - ownerAmountCents

	return StatementLineFigures{
		PeriodID: p.ID, UnitID: p.UnitID, UnitName: meta.Name, UnitTypeName: meta.UnitTypeName,
		OwnedFrom: from.String(), OwnedTo: to.String(), Nights: nightsCount,
		GrossRevenue:         core.CentsToDecimal(ownerGrossCents),
		OTACommission:        core.CentsToDecimal(ownerOTACommCents),
		Revenue:              core.CentsToDecimal(ownerRevCents),
		Costs:                ownerCosts,
		CostsTotal:           core.CentsToDecimal(ownerCostsTotal),
		Net:                  core.CentsToDecimal(ownerNetCents),
		ManagementFeePercent: p.ManagementFeePercent.Round(2),
		OwnershipSharePct:    ownerSharePct,
		OwnerAmount:          core.CentsToDecimal(ownerAmountCents),
		ManagementFeeAmount:  core.CentsToDecimal(ownerFeeCents),
	}
}
