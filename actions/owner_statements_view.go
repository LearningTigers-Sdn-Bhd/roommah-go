package actions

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

type StaffOwnerStatementRow struct {
	OwnerID             int64        `json:"ownerId"`
	OwnerName           string       `json:"ownerName"`
	UnitCount           int          `json:"unitCount"`
	Status              string       `json:"status"`
	StatusBadge         models.Badge `json:"statusBadge"`
	StatementID         *int64       `json:"statementId"`
	Number              *string      `json:"number"`
	Revision            int          `json:"revision"`
	RevisionLabel       string       `json:"revisionLabel"`
	OutOfDate           bool         `json:"outOfDate"`
	TotalRevenue        string       `json:"totalRevenue"`
	TotalCosts          string       `json:"totalCosts"`
	TotalNet            string       `json:"totalNet"`
	ManagementFeeAmount string       `json:"managementFeeAmount"`
	OwnerAmount         string       `json:"ownerAmount"`
	OwnerAmountNegative bool         `json:"ownerAmountNegative"`
	PaidAmount          string       `json:"paidAmount"`
	RemainingAmount     string       `json:"remainingAmount"`
}

type StaffOwnerStatementsPage struct {
	Month             string                   `json:"month"`
	MonthLabel        string                   `json:"monthLabel"`
	CanIssueMonth     bool                     `json:"canIssueMonth"`
	Currency          string                   `json:"currency"`
	Rows              []StaffOwnerStatementRow `json:"rows"`
	TotalRevenue      string                   `json:"totalRevenue"`
	TotalCosts        string                   `json:"totalCosts"`
	TotalOwnerAmount  string                   `json:"totalOwnerAmount"`
	TotalManagement   string                   `json:"totalManagementFee"`
	TotalPaid         string                   `json:"totalPaid"`
	PendingIssueCount int                      `json:"pendingIssueCount"`
}

type StatementRevisionRow struct {
	ID            int64        `json:"id"`
	Number        string       `json:"number"`
	Revision      int          `json:"revision"`
	RevisionLabel string       `json:"revisionLabel"`
	Status        string       `json:"status"`
	StatusBadge   models.Badge `json:"statusBadge"`
	TotalRevenue  string       `json:"totalRevenue"`
	TotalCosts    string       `json:"totalCosts"`
	OwnerAmount   string       `json:"ownerAmount"`
	IssuedAt      string       `json:"issuedAt"`
	SupersededAt  *string      `json:"supersededAt"`
	ArchivedAt    *string      `json:"archivedAt"`
}

type StaffOwnerStatementDetail struct {
	OwnerID             int64                          `json:"ownerId"`
	OwnerName           string                         `json:"ownerName"`
	Month               string                         `json:"month"`
	MonthLabel          string                         `json:"monthLabel"`
	CanIssueMonth       bool                           `json:"canIssueMonth"`
	Currency            string                         `json:"currency"`
	Today               string                         `json:"today"`
	Bank                *MaskedBankAccountView         `json:"bank"`
	Live                models.OwnerStatementSnapshot  `json:"live"`
	Current             *StatementRevisionRow          `json:"current"`
	CurrentSnapshot     *models.OwnerStatementSnapshot `json:"currentSnapshot"`
	OutOfDate           bool                           `json:"outOfDate"`
	OwnerAmountNegative bool                           `json:"ownerAmountNegative"`
	PaidAmount          string                         `json:"paidAmount"`
	RemainingAmount     string                         `json:"remainingAmount"`
	CanRecordPayout     bool                           `json:"canRecordPayout"`
	Revisions           []StatementRevisionRow         `json:"revisions"`
	Payouts             []OwnerPayoutView              `json:"payouts"`
}

func DefaultStatementMonth(prop *models.Property) date.Date {
	return core.MonthStart(prop.BusinessDate).AddMonths(-1)
}

func ListStaffOwnerStatements(ctx context.Context, prop *models.Property, monthParam string) (StaffOwnerStatementsPage, error) {
	firstDay := DefaultStatementMonth(prop)
	if monthParam != "" {
		parsed, err := ParseStatementMonth(monthParam)
		if err != nil {
			return StaffOwnerStatementsPage{}, err
		}
		firstDay = parsed
	}

	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil {
		return StaffOwnerStatementsPage{}, err
	}
	mctx, err := PrepareCostMonthContext(ctx, prop.ID, firstDay, setting.OwnerRevenueBase, false)
	if err != nil {
		return StaffOwnerStatementsPage{}, err
	}
	ownerNames, err := loadPropertyOwnerNames(ctx, prop.ID)
	if err != nil {
		return StaffOwnerStatementsPage{}, err
	}
	ownerIDs, err := collectStatementCandidateOwners(ctx, prop.ID, firstDay)
	if err != nil {
		return StaffOwnerStatementsPage{}, err
	}

	rows, totals, pending, err := buildStaffStatementRows(ctx, prop, firstDay, mctx, ownerIDs, ownerNames)
	if err != nil {
		return StaffOwnerStatementsPage{}, err
	}

	return StaffOwnerStatementsPage{
		Month: firstDay.Format("2006-01"), MonthLabel: firstDay.Format("January 2006"),
		CanIssueMonth: monthEnd(firstDay).Before(prop.BusinessDate), Currency: prop.Currency,
		Rows: rows, TotalRevenue: core.CentsToDecimal(totals[0]).String(), TotalCosts: core.CentsToDecimal(totals[1]).String(),
		TotalOwnerAmount: core.CentsToDecimal(totals[2]).String(), TotalManagement: core.CentsToDecimal(totals[3]).String(),
		TotalPaid: core.CentsToDecimal(totals[4]).String(), PendingIssueCount: pending,
	}, nil
}

func buildStaffStatementRows(
	ctx context.Context,
	prop *models.Property,
	firstDay date.Date,
	mctx CostMonthContext,
	ownerIDs []int64,
	ownerNames map[int64]string,
) ([]StaffOwnerStatementRow, [5]int64, int, error) {
	var totals [5]int64
	pending := 0
	rows := make([]StaffOwnerStatementRow, 0, len(ownerIDs))

	for _, oid := range ownerIDs {
		calc, err := CalculateOwnerStatement(ctx, prop, oid, firstDay, &mctx)
		if err != nil {
			return nil, totals, 0, err
		}
		cur, err := findIssuedStatementForOwnerMonth(ctx, prop.ID, oid, firstDay)
		if err != nil {
			return nil, totals, 0, err
		}
		paidCents, err := loadOwnerMonthPaidCents(ctx, prop.ID, oid, firstDay)
		if err != nil {
			return nil, totals, 0, err
		}
		row := assembleStaffStatementRow(oid, ownerNames[oid], calc, cur, paidCents)
		if row.Status == "not_issued" || row.OutOfDate {
			pending++
		}
		totals[0] += core.DecimalToCents(numeric.MustParse(row.TotalRevenue))
		totals[1] += core.DecimalToCents(numeric.MustParse(row.TotalCosts))
		totals[2] += core.DecimalToCents(numeric.MustParse(row.OwnerAmount))
		totals[3] += core.DecimalToCents(numeric.MustParse(row.ManagementFeeAmount))
		totals[4] += paidCents
		rows = append(rows, row)
	}

	sort.Slice(rows, func(i, j int) bool { return rows[i].OwnerName < rows[j].OwnerName })
	return rows, totals, pending, nil
}

func assembleStaffStatementRow(oid int64, name string, calc OwnerStatementCalculation, cur *models.OwnerStatement, paidCents int64) StaffOwnerStatementRow {
	rev, costs, net, fee, ownerAmt := calc.TotalRevenue, calc.TotalCosts, calc.TotalNet, calc.ManagementFeeAmount, calc.OwnerAmount
	status := "not_issued"
	badge := models.Badge{Value: "not_issued", Label: "Not issued", Tone: models.ToneNeutral}
	outOfDate := false
	var stmtID *int64
	var number *string
	revNum := 0
	revLabel := ""

	if cur != nil {
		rev, costs, net, fee, ownerAmt = cur.TotalRevenue, cur.TotalCosts, cur.TotalNet, cur.ManagementFeeAmount, cur.OwnerAmount
		stmtID = new(cur.ID)
		number = new(cur.Number)
		revNum = cur.Revision
		revLabel = cur.RevisionLabel()
		if statementOutOfDate(*cur, calc) {
			status = "out_of_date"
			badge = models.Badge{Value: "out_of_date", Label: "Out of date", Tone: models.ToneWarning}
			outOfDate = true
		} else {
			status = "issued"
			badge = cur.Status.Badge()
		}
	}

	remCents := maxInt64(0, core.DecimalToCents(ownerAmt)-paidCents)
	return StaffOwnerStatementRow{
		OwnerID: oid, OwnerName: name, UnitCount: len(calc.Lines), Status: status, StatusBadge: badge,
		StatementID: stmtID, Number: number, Revision: revNum, RevisionLabel: revLabel, OutOfDate: outOfDate,
		TotalRevenue: rev.Round(2).String(), TotalCosts: costs.Round(2).String(), TotalNet: net.Round(2).String(),
		ManagementFeeAmount: fee.Round(2).String(), OwnerAmount: ownerAmt.Round(2).String(),
		OwnerAmountNegative: ownerAmt.Sign() < 0, PaidAmount: core.CentsToDecimal(paidCents).String(),
		RemainingAmount: core.CentsToDecimal(remCents).String(),
	}
}

func LoadStaffOwnerStatementDetail(ctx context.Context, prop *models.Property, ownerID int64, monthParam string) (StaffOwnerStatementDetail, error) {
	firstDay, err := ParseStatementMonth(monthParam)
	if err != nil {
		return StaffOwnerStatementDetail{}, err
	}
	owner, err := model.Query[models.UnitOwner]().WhereEq("id", ownerID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return StaffOwnerStatementDetail{}, err
	}
	calc, err := CalculateOwnerStatement(ctx, prop, owner.ID, firstDay, nil)
	if err != nil {
		return StaffOwnerStatementDetail{}, err
	}
	revs, err := db.Select[models.OwnerStatement](ctx, `
		select * from owner_statements where property_id = ? and unit_owner_id = ? and month = ? order by revision desc
	`, prop.ID, owner.ID, firstDay)
	if err != nil {
		return StaffOwnerStatementDetail{}, err
	}
	payouts, err := loadOwnerPayoutViews(ctx, prop.ID, owner.ID, &firstDay)
	if err != nil {
		return StaffOwnerStatementDetail{}, err
	}
	paidCents, err := loadOwnerMonthPaidCents(ctx, prop.ID, owner.ID, firstDay)
	if err != nil {
		return StaffOwnerStatementDetail{}, err
	}

	var bankView *MaskedBankAccountView
	if b, err := model.Query[models.UnitOwnerBankAccount]().WhereEq("property_id", prop.ID).WhereEq("unit_owner_id", owner.ID).First(ctx); err == nil {
		bankView = &MaskedBankAccountView{BankName: b.BankName, AccountName: b.AccountName, AccountNumber: b.MaskedAccountNumber(), SwiftCode: b.SwiftCode}
	}

	var curRow *StatementRevisionRow
	var curSnap *models.OwnerStatementSnapshot
	outOfDate := false
	activeOwnerAmt := calc.OwnerAmount
	revRows := make([]StatementRevisionRow, 0, len(revs))
	for _, s := range revs {
		rr := toRevisionRow(s)
		revRows = append(revRows, rr)
		if s.Status == models.OwnerStatementIssued && curRow == nil {
			copyRow := rr
			copySnap := s.Snapshot.V
			curRow = &copyRow
			curSnap = &copySnap
			outOfDate = statementOutOfDate(s, calc)
			activeOwnerAmt = s.OwnerAmount
		}
	}

	remCents := maxInt64(0, core.DecimalToCents(activeOwnerAmt)-paidCents)
	return StaffOwnerStatementDetail{
		OwnerID: owner.ID, OwnerName: owner.Name, Month: firstDay.Format("2006-01"), MonthLabel: firstDay.Format("January 2006"),
		CanIssueMonth: monthEnd(firstDay).Before(prop.BusinessDate), Currency: prop.Currency, Today: prop.BusinessDate.String(),
		Bank: bankView, Live: buildStatementSnapshot(prop, owner, firstDay, calc), Current: curRow, CurrentSnapshot: curSnap,
		OutOfDate: outOfDate, OwnerAmountNegative: activeOwnerAmt.Sign() < 0, PaidAmount: core.CentsToDecimal(paidCents).String(),
		RemainingAmount: core.CentsToDecimal(remCents).String(), CanRecordPayout: curRow != nil && remCents > 0,
		Revisions: revRows, Payouts: payouts,
	}, nil
}

func toRevisionRow(s models.OwnerStatement) StatementRevisionRow {
	var supAt, archAt *string
	if s.SupersededAt != nil {
		supAt = new(s.SupersededAt.Format("2006-01-02 15:04"))
	}
	if s.ArchivedAt != nil {
		archAt = new(s.ArchivedAt.Format("2006-01-02 15:04"))
	}
	return StatementRevisionRow{
		ID: s.ID, Number: s.Number, Revision: s.Revision, RevisionLabel: s.RevisionLabel(),
		Status: string(s.Status), StatusBadge: s.Status.Badge(),
		TotalRevenue: s.TotalRevenue.Round(2).String(), TotalCosts: s.TotalCosts.Round(2).String(),
		OwnerAmount: s.OwnerAmount.Round(2).String(), IssuedAt: s.IssuedAt.Format("2006-01-02 15:04"),
		SupersededAt: supAt, ArchivedAt: archAt,
	}
}

func collectStatementCandidateOwners(ctx context.Context, propertyID int64, firstDay date.Date) ([]int64, error) {
	held, err := findOwnersHoldingUnitsInMonth(ctx, propertyID, firstDay)
	if err != nil {
		return nil, err
	}
	stated, err := db.Select[int64](ctx, "select distinct unit_owner_id from owner_statements where property_id = ? and month = ?", propertyID, firstDay)
	if err != nil {
		return nil, err
	}
	seen := map[int64]bool{}
	var out []int64
	for _, id := range append(held, stated...) {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
