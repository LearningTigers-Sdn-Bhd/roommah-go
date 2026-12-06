package documents

import (
	"strings"

	"go.laravel.com/web"

	"app/actions/commissions"
	"app/actions/core"
	"app/integrations/pdfdoc"
	"app/models"
)

func PayoutVoucher(property *models.Property, voucher models.PayoutVoucher, bank commissions.VoucherBank, entries []models.CommissionEntry) *web.Response {
	summary := [][]string{
		{"Period", voucher.PeriodStart.String() + " to " + voucher.PeriodEnd.String()},
		{"Due", voucher.DueOn.String()}, {"Status", strings.ReplaceAll(string(voucher.Status), "_", " ")},
		{"Amount (" + property.Currency + ")", voucher.Amount.Round(2).String()},
	}
	if voucher.PaidOn != nil {
		summary = append(summary, []string{"Paid on", voucher.PaidOn.String()}, []string{"Transfer reference", core.DerefString(voucher.PaidReference)})
	}
	if bank.LastFour != "" {
		summary = append(summary, []string{"Bank", bank.BankName}, []string{"Beneficiary", bank.Beneficiary}, []string{"Account", "Ending in " + bank.LastFour})
	}
	lines := pdfdoc.Table{Title: "Voucher entries", Columns: []pdfdoc.Column{{Heading: "Due date"}, {Heading: "Entry"}, {Heading: "Reason"}, amountColumn("Amount", property.Currency)}}
	for _, entry := range entries {
		lines.Rows = append(lines.Rows, []string{entry.DueDate.String(), strings.ReplaceAll(string(entry.Kind), "_", " "),
			core.DerefString(entry.Reason), entry.Amount.Round(2).String()})
	}
	lines.Totals = []string{"Total", "", "", voucher.Amount.Round(2).String()}
	return response(voucher.Number, pdfdoc.Document{Title: "Payout voucher " + voucher.Number, Subtitle: property.Name,
		Tables: []pdfdoc.Table{details("Voucher details", summary), lines}})
}
