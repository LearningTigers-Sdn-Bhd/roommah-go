package ledger_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

func TestStaySummaryShowsAvailableBankAccounts(t *testing.T) {
	client := tests.New(t)
	f := fixtures.CreateStayFixture(client)
	stay := fixtures.CreateBookedStay(t, f, f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(1), client)
	client = client.ActingAs(&f.User)
	client.Create(factories.PropertyBankAccount)
	available := client.Create(factories.PropertyBankAccount.For("property", f.Prop))
	client.Create(factories.PropertyBankAccount.For("property", f.Prop), func(a *models.PropertyBankAccount) { a.Active = false })

	base := "/p/" + f.Prop.Code
	client.PutJSON(base+"/settings/printing", map[string]any{
		"show_address": true, "show_contact": true, "show_registration_number": true, "show_tin": false,
		"invoice_prefix": "INV", "receipt_prefix": "RCP", "refund_prefix": "RFN", "payment_notes": "  DuitNow QR at the front desk  ",
	}).AssertRedirect(base + "/settings/printing")
	client.GetJSON(fmt.Sprintf("%s/stays/%d/summary", base, stay.ID)).AssertOK().
		AssertJSONCount("bank_accounts", 1).AssertJSONPath("bank_accounts.0.account_number", available.AccountNumber).
		AssertJSONPath("payment_notes", "DuitNow QR at the front desk")
}
