package owners

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrStatementMonthNotCompleted   = errors.New("statements can only be issued for completed calendar months")
	ErrStatementOwnerNoUnitsInMonth = errors.New("this owner held no units in the selected month")
	ErrStatementRevisionConflict    = errors.New("a newer revision of this statement was already issued; refresh and try again")
	ErrStatementAlreadyArchived     = errors.New("this statement is already archived")
	ErrStatementHasPayoutsNoArchive = errors.New("cannot archive an issued statement with payouts recorded; reissue a new revision instead")
	ErrStatementInvalidMonthParam   = errors.New("invalid month format; use YYYY-MM")
)

func init() {
	periodLockedByStatementHook = isOwnershipPeriodLockedByStatement
}

func isOwnershipPeriodLockedByStatement(ctx context.Context, propID int64, period models.UnitOwnershipPeriod) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from owner_statements os
			join unit_ownership_shares uos on uos.unit_owner_id = os.unit_owner_id and uos.property_id = os.property_id
			where os.property_id = ? and uos.period_id = ?
			  and os.status in ('issued', 'superseded')
			  and os.month >= date_trunc('month', ?::date)::date
			  and (?::date is null or os.month <= date_trunc('month', ?::date)::date)
		)
	`, propID, period.ID, period.StartsOn, period.EndsOn, period.EndsOn)
}

func ParseStatementMonth(raw string) (date.Date, error) {
	t, err := time.Parse("2006-01", strings.TrimSpace(raw))
	if err != nil {
		return date.Date{}, ErrStatementInvalidMonthParam
	}
	return date.Date{Year: t.Year(), Month: t.Month(), Day: 1}, nil
}

func IssueOwnerStatement(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	ownerID int64,
	month date.Date,
	expectedRevision *int,
) (models.OwnerStatement, error) {
	firstDay := core.MonthStart(month)
	if !monthEnd(firstDay).Before(prop.BusinessDate) {
		return models.OwnerStatement{}, ErrStatementMonthNotCompleted
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.OwnerStatement, error) {
		owner, err := db.SelectOne[models.UnitOwner](ctx, "select * from unit_owners where id = ? and property_id = ? for update", ownerID, prop.ID)
		if err != nil {
			return models.OwnerStatement{}, err
		}

		current, maxRev, err := loadLatestOwnerStatementTx(ctx, prop.ID, owner.ID, firstDay)
		if err != nil {
			return models.OwnerStatement{}, err
		}
		curRev := 0
		if current != nil {
			curRev = current.Revision
		}
		if expectedRevision != nil && *expectedRevision != curRev {
			return models.OwnerStatement{}, ErrStatementRevisionConflict
		}

		calc, err := CalculateOwnerStatement(ctx, prop, owner.ID, firstDay, nil)
		if err != nil {
			return models.OwnerStatement{}, err
		}
		if len(calc.Lines) == 0 {
			return models.OwnerStatement{}, ErrStatementOwnerNoUnitsInMonth
		}

		st, err := persistIssuedStatementTx(ctx, prop, actor, owner, firstDay, current, maxRev+1, calc)
		if err != nil {
			return models.OwnerStatement{}, err
		}

		ev := "owner_statement.issued"
		if st.Revision > 1 {
			ev = "owner_statement.reissued"
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, ev, "owner_statement", st.ID, map[string]any{
			"number": st.Number, "unit_owner_id": owner.ID, "month": firstDay.Format("2006-01"),
			"revision": st.Revision, "total_revenue": st.TotalRevenue.String(),
			"total_costs": st.TotalCosts.String(), "total_net": st.TotalNet.String(),
			"owner_amount": st.OwnerAmount.String(), "management_fee_amount": st.ManagementFeeAmount.String(),
		})
		return st, err
	})
}

func IssueAllOwnerStatements(ctx context.Context, prop *models.Property, actor *models.User, month date.Date) (int, int, error) {
	firstDay := core.MonthStart(month)
	if !monthEnd(firstDay).Before(prop.BusinessDate) {
		return 0, 0, ErrStatementMonthNotCompleted
	}

	ownerIDs, err := findOwnersHoldingUnitsInMonth(ctx, prop.ID, firstDay)
	if err != nil {
		return 0, 0, err
	}
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return 0, 0, err
	}
	mctx, err := PrepareCostMonthContext(ctx, prop.ID, firstDay, setting.OwnerRevenueBase, false)
	if err != nil {
		return 0, 0, err
	}

	issuedCount, skippedCount := 0, 0
	for _, oid := range ownerIDs {
		calc, err := CalculateOwnerStatement(ctx, prop, oid, firstDay, &mctx)
		if err != nil {
			return issuedCount, skippedCount, err
		}
		if len(calc.Lines) == 0 {
			continue
		}
		cur, err := findIssuedStatementForOwnerMonth(ctx, prop.ID, oid, firstDay)
		if err != nil {
			return issuedCount, skippedCount, err
		}
		if cur != nil && !statementOutOfDate(*cur, calc) {
			skippedCount++
			continue
		}
		var expRev *int
		if cur != nil {
			expRev = new(cur.Revision)
		}
		if _, err := IssueOwnerStatement(ctx, prop, actor, oid, firstDay, expRev); err != nil {
			return issuedCount, skippedCount, err
		}
		issuedCount++
	}

	if issuedCount > 0 {
		_ = core.LogActivity(ctx, new(prop.ID), actor, "owner_statement.issued_all", "property", prop.ID, map[string]any{
			"month": firstDay.Format("2006-01"), "issued_count": issuedCount, "skipped_count": skippedCount,
		})
	}
	return issuedCount, skippedCount, nil
}

func ArchiveOwnerStatement(ctx context.Context, prop *models.Property, actor *models.User, statementID int64) (models.OwnerStatement, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.OwnerStatement, error) {
		st, err := db.SelectOne[models.OwnerStatement](ctx, "select * from owner_statements where id = ? and property_id = ? for update", statementID, prop.ID)
		if err != nil {
			return models.OwnerStatement{}, err
		}
		if st.Status == models.OwnerStatementArchived {
			return models.OwnerStatement{}, ErrStatementAlreadyArchived
		}
		if st.Status == models.OwnerStatementIssued {
			paidCents, err := loadOwnerMonthPaidCents(ctx, prop.ID, st.UnitOwnerID, st.Month)
			if err != nil {
				return models.OwnerStatement{}, err
			}
			if paidCents > 0 {
				return models.OwnerStatement{}, ErrStatementHasPayoutsNoArchive
			}
		}

		now := date.Now(ctx)
		var actorID *int64
		if actor != nil {
			actorID = new(actor.ID)
		}
		st.Status = models.OwnerStatementArchived
		st.ArchivedAt = &now
		st.ArchivedBy = actorID
		if _, err := db.Exec(ctx, `
			update owner_statements set status = 'archived', archived_at = ?, archived_by = ?, updated_at = now()
			where id = ? and property_id = ?
		`, now, actorID, st.ID, prop.ID); err != nil {
			return models.OwnerStatement{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "owner_statement.archived", "owner_statement", st.ID, map[string]any{
			"number": st.Number, "month": st.Month.Format("2006-01"), "revision": st.Revision,
		})
		return st, err
	})
}

func persistIssuedStatementTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	owner models.UnitOwner,
	firstDay date.Date,
	prevIssued *models.OwnerStatement,
	revision int,
	calc OwnerStatementCalculation,
) (models.OwnerStatement, error) {
	now := date.Now(ctx)
	if prevIssued != nil {
		if _, err := db.Exec(ctx, `
			update owner_statements set status = 'superseded', superseded_at = ?, updated_at = now()
			where id = ? and property_id = ?
		`, now, prevIssued.ID, prop.ID); err != nil {
			return models.OwnerStatement{}, err
		}
	}

	seq, err := core.NextPropertySequence(ctx, "owner_statements", prop.ID)
	if err != nil {
		return models.OwnerStatement{}, err
	}
	var actorID *int64
	if actor != nil {
		actorID = new(actor.ID)
	}

	snap := buildStatementSnapshot(prop, owner, firstDay, calc)
	st := models.OwnerStatement{
		PropertyID: prop.ID, UnitOwnerID: owner.ID, Number: fmt.Sprintf("OS-%s-%05d", prop.Code, seq),
		Month: firstDay, Revision: revision, Status: models.OwnerStatementIssued, RevenueBase: calc.RevenueBase,
		TotalRevenue: calc.TotalRevenue.Round(2), OTACommissionTotal: calc.OTACommissionTotal.Round(2),
		TotalCosts: calc.TotalCosts.Round(2), TotalNet: calc.TotalNet.Round(2),
		ManagementFeeAmount: calc.ManagementFeeAmount.Round(2), OwnerAmount: calc.OwnerAmount.Round(2),
		LedgerPaymentsTotal: calc.LedgerPaymentsTotal.Round(2), LedgerRefundsTotal: calc.LedgerRefundsTotal.Round(2),
		Snapshot: db.NewJSON(snap), IssuedAt: now, IssuedBy: actorID,
	}
	if err := model.Create(ctx, &st); err != nil {
		return models.OwnerStatement{}, err
	}
	if prevIssued != nil {
		if _, err := db.Exec(ctx, `
			update owner_statements set superseded_by_id = ?, updated_at = now()
			where id = ? and property_id = ?
		`, st.ID, prevIssued.ID, prop.ID); err != nil {
			return models.OwnerStatement{}, err
		}
	}
	return st, nil
}

func buildStatementSnapshot(prop *models.Property, owner models.UnitOwner, firstDay date.Date, calc OwnerStatementCalculation) models.OwnerStatementSnapshot {
	lines := make([]models.OwnerStatementSnapshotLine, 0, len(calc.Lines))
	for _, l := range calc.Lines {
		costs := make([]models.OwnerStatementCostItem, 0, len(l.Costs))
		for _, c := range l.Costs {
			costs = append(costs, models.OwnerStatementCostItem{Name: c.Name, Category: c.Category, Amount: c.Amount})
		}
		lines = append(lines, models.OwnerStatementSnapshotLine{
			FreeStayKind: l.FreeStayKind,
			PeriodID:     l.PeriodID, UnitID: l.UnitID, UnitName: l.UnitName, UnitTypeName: l.UnitTypeName,
			OwnedFrom: l.OwnedFrom, OwnedTo: l.OwnedTo, Nights: l.Nights,
			GrossRevenue: l.GrossRevenue.Round(2).String(), OTACommission: l.OTACommission.Round(2).String(),
			Revenue: l.Revenue.Round(2).String(), Costs: costs, CostsTotal: l.CostsTotal.Round(2).String(),
			Net: l.Net.Round(2).String(), ManagementFeePercent: l.ManagementFeePercent.Round(2).String(),
			OwnershipSharePct: l.OwnershipSharePct.Round(2).String(),
			OwnerAmount:       l.OwnerAmount.Round(2).String(), ManagementFeeAmount: l.ManagementFeeAmount.Round(2).String(),
		})
	}
	return models.OwnerStatementSnapshot{
		PropertyName: prop.Name, Currency: prop.Currency, OwnerName: owner.Name,
		Month: firstDay.Format("2006-01"), MonthLabel: firstDay.Format("January 2006"),
		RevenueBase: string(calc.RevenueBase), Lines: lines,
		TotalRevenue: calc.TotalRevenue.Round(2).String(), OTACommissionTotal: calc.OTACommissionTotal.Round(2).String(),
		TotalCosts: calc.TotalCosts.Round(2).String(), TotalNet: calc.TotalNet.Round(2).String(),
		OwnerAmount: calc.OwnerAmount.Round(2).String(), ManagementFeeAmount: calc.ManagementFeeAmount.Round(2).String(),
		LedgerPaymentsTotal: calc.LedgerPaymentsTotal.Round(2).String(), LedgerRefundsTotal: calc.LedgerRefundsTotal.Round(2).String(),
	}
}

func statementOutOfDate(issued models.OwnerStatement, live OwnerStatementCalculation) bool {
	return !issued.TotalRevenue.Equal(live.TotalRevenue.Round(2)) ||
		!issued.OTACommissionTotal.Equal(live.OTACommissionTotal.Round(2)) ||
		!issued.TotalCosts.Equal(live.TotalCosts.Round(2)) ||
		!issued.TotalNet.Equal(live.TotalNet.Round(2)) ||
		!issued.OwnerAmount.Equal(live.OwnerAmount.Round(2)) ||
		!issued.ManagementFeeAmount.Equal(live.ManagementFeeAmount.Round(2)) ||
		issued.RevenueBase != live.RevenueBase
}

func loadLatestOwnerStatementTx(ctx context.Context, propertyID, ownerID int64, firstDay date.Date) (*models.OwnerStatement, int, error) {
	rows, err := db.Select[models.OwnerStatement](ctx, `
		select * from owner_statements
		where property_id = ? and unit_owner_id = ? and month = ?
		order by revision desc
	`, propertyID, ownerID, firstDay)
	if err != nil {
		return nil, 0, err
	}
	var current *models.OwnerStatement
	maxRev := 0
	for i := range rows {
		if rows[i].Revision > maxRev {
			maxRev = rows[i].Revision
		}
		if rows[i].Status == models.OwnerStatementIssued && current == nil {
			current = &rows[i]
		}
	}
	return current, maxRev, nil
}

func findIssuedStatementForOwnerMonth(ctx context.Context, propertyID, ownerID int64, firstDay date.Date) (*models.OwnerStatement, error) {
	row, err := db.SelectOne[models.OwnerStatement](ctx, `
		select * from owner_statements
		where property_id = ? and unit_owner_id = ? and month = ? and status = 'issued'
	`, propertyID, ownerID, firstDay)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func findOwnersHoldingUnitsInMonth(ctx context.Context, propertyID int64, firstDay date.Date) ([]int64, error) {
	lastDay := monthEnd(firstDay)
	return db.Select[int64](ctx, `
		select distinct uos.unit_owner_id
		from unit_ownership_periods p
		join unit_ownership_shares uos on uos.period_id = p.id
		where p.property_id = ? and p.starts_on <= ? and (p.ends_on is null or p.ends_on >= ?)
		order by uos.unit_owner_id asc
	`, propertyID, lastDay, firstDay)
}
