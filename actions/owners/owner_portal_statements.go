package owners

import (
	"context"

	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

// OwnerPortalStatementRow exposes ONLY owner-safe figures (never management fee or operator totals).
type OwnerPortalStatementRow struct {
	ID                  int64  `json:"id"`
	Number              string `json:"number"`
	Month               string `json:"month"`
	MonthLabel          string `json:"monthLabel"`
	Revision            int    `json:"revision"`
	RevisionLabel       string `json:"revisionLabel"`
	IsRevised           bool   `json:"isRevised"`
	TotalRevenue        string `json:"totalRevenue"`
	TotalCosts          string `json:"totalCosts"`
	TotalNet            string `json:"totalNet"`
	OwnerAmount         string `json:"ownerAmount"`
	OwnerAmountNegative bool   `json:"ownerAmountNegative"`
	PaidAmount          string `json:"paidAmount"`
	RemainingAmount     string `json:"remainingAmount"`
	IssuedAt            string `json:"issuedAt"`
}

type OwnerPortalStatementsPage struct {
	ShowAmounts bool                      `json:"showAmounts"`
	Currency    string                    `json:"currency"`
	Statements  []OwnerPortalStatementRow `json:"statements"`
	Forecast    []ForecastMonthView       `json:"forecast"`
}

// OwnerPortalStatementLine omits management fee amounts and operator totals.
type OwnerPortalStatementLine struct {
	FreeStayKind      models.FreeStayKind             `json:"freeStayKind,omitempty"`
	UnitName          string                          `json:"unitName"`
	UnitTypeName      string                          `json:"unitTypeName"`
	OwnedFrom         string                          `json:"ownedFrom"`
	OwnedTo           string                          `json:"ownedTo"`
	Nights            int                             `json:"nights"`
	Revenue           string                          `json:"revenue"`
	Costs             []models.OwnerStatementCostItem `json:"costs"`
	CostsTotal        string                          `json:"costsTotal"`
	Net               string                          `json:"net"`
	OwnershipSharePct string                          `json:"ownershipSharePercent"`
	OwnerAmount       string                          `json:"ownerAmount"`
}

type OwnerPortalStatementDetail struct {
	ID                  int64                      `json:"id"`
	Number              string                     `json:"number"`
	Month               string                     `json:"month"`
	MonthLabel          string                     `json:"monthLabel"`
	Revision            int                        `json:"revision"`
	RevisionLabel       string                     `json:"revisionLabel"`
	IsRevised           bool                       `json:"isRevised"`
	Currency            string                     `json:"currency"`
	PropertyName        string                     `json:"propertyName"`
	OwnerName           string                     `json:"ownerName"`
	TotalRevenue        string                     `json:"totalRevenue"`
	TotalCosts          string                     `json:"totalCosts"`
	TotalNet            string                     `json:"totalNet"`
	OwnerAmount         string                     `json:"ownerAmount"`
	OwnerAmountNegative bool                       `json:"ownerAmountNegative"`
	PaidAmount          string                     `json:"paidAmount"`
	RemainingAmount     string                     `json:"remainingAmount"`
	IssuedAt            string                     `json:"issuedAt"`
	Lines               []OwnerPortalStatementLine `json:"lines"`
	Payouts             []OwnerPayoutView          `json:"payouts"`
}

func LoadOwnerPortalStatements(ctx context.Context, prop *models.Property, scope OwnerPortalScope) (OwnerPortalStatementsPage, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return OwnerPortalStatementsPage{}, err
	}
	stmts, err := db.Select[models.OwnerStatement](ctx, `
		select * from owner_statements
		where property_id = ? and unit_owner_id = ? and status = 'issued'
		order by month desc
	`, scope.PropertyID, scope.OwnerID)
	if err != nil {
		return OwnerPortalStatementsPage{}, err
	}

	rows := make([]OwnerPortalStatementRow, 0, len(stmts))
	for _, s := range stmts {
		paidCents, err := loadOwnerMonthPaidCents(ctx, scope.PropertyID, scope.OwnerID, s.Month)
		if err != nil {
			return OwnerPortalStatementsPage{}, err
		}
		remCents := maxInt64(0, core.DecimalToCents(s.OwnerAmount)-paidCents)
		rows = append(rows, OwnerPortalStatementRow{
			ID: s.ID, Number: s.Number, Month: s.Month.Format("2006-01"), MonthLabel: s.Month.Format("January 2006"),
			Revision: s.Revision, RevisionLabel: s.RevisionLabel(), IsRevised: s.IsRevised(),
			TotalRevenue: s.TotalRevenue.Round(2).String(), TotalCosts: s.TotalCosts.Round(2).String(),
			TotalNet: s.TotalNet.Round(2).String(), OwnerAmount: s.OwnerAmount.Round(2).String(),
			OwnerAmountNegative: s.OwnerAmount.Sign() < 0, PaidAmount: core.CentsToDecimal(paidCents).String(),
			RemainingAmount: core.CentsToDecimal(remCents).String(), IssuedAt: s.IssuedAt.Format("2006-01-02"),
		})
	}

	var forecast []ForecastMonthView
	if setting.UnitOwnerShowAmounts {
		forecast, err = CalculateOwnerForecast(ctx, prop, scope.OwnerID, core.MonthStart(prop.BusinessDate), 12)
		if err != nil {
			return OwnerPortalStatementsPage{}, err
		}
	}

	return OwnerPortalStatementsPage{
		ShowAmounts: setting.UnitOwnerShowAmounts,
		Currency:    prop.Currency,
		Statements:  rows,
		Forecast:    forecast,
	}, nil
}

func LoadOwnerPortalStatementDetail(ctx context.Context, prop *models.Property, scope OwnerPortalScope, statementID int64) (OwnerPortalStatementDetail, error) {
	st, err := db.SelectOne[models.OwnerStatement](ctx, `
		select * from owner_statements
		where id = ? and property_id = ? and unit_owner_id = ? and status = 'issued'
	`, statementID, scope.PropertyID, scope.OwnerID)
	if db.IsNotFound(err) {
		return OwnerPortalStatementDetail{}, ErrOwnerScopeNotFound
	}
	if err != nil {
		return OwnerPortalStatementDetail{}, err
	}

	paidCents, err := loadOwnerMonthPaidCents(ctx, scope.PropertyID, scope.OwnerID, st.Month)
	if err != nil {
		return OwnerPortalStatementDetail{}, err
	}
	payouts, err := loadOwnerPayoutViews(ctx, scope.PropertyID, scope.OwnerID, &st.Month)
	if err != nil {
		return OwnerPortalStatementDetail{}, err
	}

	snap := st.Snapshot.V
	lines := make([]OwnerPortalStatementLine, 0, len(snap.Lines))
	for _, l := range snap.Lines {
		lines = append(lines, OwnerPortalStatementLine{
			FreeStayKind: l.FreeStayKind,
			UnitName:     l.UnitName, UnitTypeName: l.UnitTypeName,
			OwnedFrom: l.OwnedFrom, OwnedTo: l.OwnedTo, Nights: l.Nights,
			Revenue: l.Revenue, Costs: l.Costs, CostsTotal: l.CostsTotal,
			Net: l.Net, OwnershipSharePct: l.OwnershipSharePct, OwnerAmount: l.OwnerAmount,
		})
	}

	remCents := maxInt64(0, core.DecimalToCents(st.OwnerAmount)-paidCents)
	return OwnerPortalStatementDetail{
		ID: st.ID, Number: st.Number, Month: st.Month.Format("2006-01"), MonthLabel: st.Month.Format("January 2006"),
		Revision: st.Revision, RevisionLabel: st.RevisionLabel(), IsRevised: st.IsRevised(),
		Currency: prop.Currency, PropertyName: snap.PropertyName, OwnerName: snap.OwnerName,
		TotalRevenue: st.TotalRevenue.Round(2).String(), TotalCosts: st.TotalCosts.Round(2).String(),
		TotalNet: st.TotalNet.Round(2).String(), OwnerAmount: st.OwnerAmount.Round(2).String(),
		OwnerAmountNegative: st.OwnerAmount.Sign() < 0, PaidAmount: core.CentsToDecimal(paidCents).String(),
		RemainingAmount: core.CentsToDecimal(remCents).String(), IssuedAt: st.IssuedAt.Format("2006-01-02"),
		Lines: lines, Payouts: payouts,
	}, nil
}

func LoadOwnerPortalPayouts(ctx context.Context, scope OwnerPortalScope) ([]OwnerPayoutView, error) {
	return loadOwnerPayoutViews(ctx, scope.PropertyID, scope.OwnerID, nil)
}

func LoadOwnerPortalPayoutDetail(ctx context.Context, scope OwnerPortalScope, payoutID int64) (OwnerPayoutView, error) {
	type joinedPayout struct {
		models.OwnerPayout
		StatementNumber string `db:"statement_number"`
	}
	row, err := db.SelectOne[joinedPayout](ctx, `
		select op.*, os.number as statement_number
		from owner_payouts op
		join owner_statements os on os.id = op.owner_statement_id
		where op.id = ? and op.property_id = ? and op.unit_owner_id = ?
	`, payoutID, scope.PropertyID, scope.OwnerID)
	if db.IsNotFound(err) {
		return OwnerPayoutView{}, ErrOwnerScopeNotFound
	}
	if err != nil {
		return OwnerPayoutView{}, err
	}
	return toPayoutView(row.OwnerPayout, row.StatementNumber), nil
}
