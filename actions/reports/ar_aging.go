package reports

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/models"
)

const (
	ArAgingKey   = "ar-aging"
	ArAgingTitle = "AR aging"
	agingNote    = "Aging uses current allocations."
)

func arAgingReport(ctx context.Context, prop *models.Property, f Filters) ([]Section, error) {
	section, err := arAgingSection(ctx, prop, nil, f.To)
	return []Section{section}, err
}

func arAgingSection(ctx context.Context, prop *models.Property, company *models.Company, day date.Date) (Section, error) {
	var companyID int64
	if company != nil {
		companyID = company.ID
	}
	balances, err := ledger.ArAgingBalances(ctx, prop.ID, companyID, day)
	if err != nil {
		return Section{}, err
	}
	if company != nil && len(balances) == 0 {
		balances = []ledger.ArAgingBalance{{CompanyID: companyID, CompanyName: company.Name}}
	}
	section := Section{
		Columns: labels("Company|$Current|$1–30|$31–60|$61–90|$Over 90|$Credit|$Total"),
		Rows:    make([][]string, 0, len(balances)), FirstColumnLinks: make(map[string]string, len(balances)),
		Note: agingNote,
	}
	for _, balance := range balances {
		section.Rows = append(section.Rows, arAgingCells(balance))
		section.FirstColumnLinks[balance.CompanyName] = fmt.Sprintf("/p/%s/finance/city-ledger/companies/%d", prop.Code, balance.CompanyID)
	}
	return section, nil
}

func arAgingCells(balance ledger.ArAgingBalance) []string {
	values := []numeric.Decimal{balance.Current, balance.Days1To30, balance.Days31To60, balance.Days61To90, balance.Over90, balance.Credit}
	var total numeric.Decimal
	row := []string{balance.CompanyName}
	for _, amount := range values {
		total = total.Add(amount)
		row = append(row, amount.Round(2).String())
	}
	return append(row, total.Round(2).String())
}

func CityLedgerReportDate(raw string, fallback, businessDate date.Date) (date.Date, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	day, err := date.Parse(raw)
	if err != nil || day.IsZero() {
		return date.Date{}, ErrReportDateInvalid
	}
	if day.After(businessDate) {
		return businessDate, nil
	}
	return day, nil
}
