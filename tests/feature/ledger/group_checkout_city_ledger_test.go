package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

func TestGroupCheckOutSettlesMasterToCityLedger(t *testing.T) {
	env := setupGroupCheckOutEnv(t, 2)
	company := env.setupCityLedger(t, "80.00", nil)
	env.client.Get(env.url).AssertInertia("Stays/Groups/CheckOut").
		AssertProp("preview.master_settlement.payer", company.Name).
		AssertProp("preview.master_settlement.warning", "")

	body := env.cityLedgerRequest()
	response := env.client.PostJSON(env.url, body).AssertRedirect(env.url)
	invoice := env.assertCityLedgerInvoice(t, company.ID, "80.00")
	response.AssertInertia("Stays/Groups/CheckOut").
		AssertFlash("toast", "Checked out 2 units and settled 0. AR invoice "+invoice.Number+" issued.")
	if invoice.IssuedOn != env.f.Prop.BusinessDate || invoice.DueOn == nil || *invoice.DueOn != invoice.IssuedOn.AddDays(30) {
		t.Fatalf("invoice dates: issued %v, due %v", invoice.IssuedOn, invoice.DueOn)
	}
	env.client.PostJSON(env.url, body).AssertInvalid("check_out")
	env.client.AssertDatabaseCount("ar_invoices", 1)
	env.client.AssertDatabaseCount("payments", 0)
	env.client.AssertDatabaseHas("activity_logs", db.Values{"event": "ar_invoice.created", "subject_id": company.ID})
}

func TestGroupCheckOutRejectsIneligibleCityLedgerCompany(t *testing.T) {
	for _, status := range []models.CompanyStatus{models.CompanyActive, models.CompanySuspended} {
		t.Run(string(status), func(t *testing.T) {
			env := setupGroupCheckOutEnv(t, 2)
			env.setupCityLedger(t, "80.00", func(c *models.Company) {
				c.Status, c.DirectBillEnabled = status, status != models.CompanyActive
			})
			env.client.Get(env.url).AssertInertia("Stays/Groups/CheckOut").AssertProp("preview.master_settlement", nil)
			env.client.PostJSON(env.url, env.cityLedgerRequest()).
				AssertInvalidMessage("check_out", "The company must be active and enabled for direct billing.")
			env.assertCityLedgerRollback()
		})
	}
}

func TestGroupCheckOutCityLedgerWarnsOverCreditLimit(t *testing.T) {
	env := setupGroupCheckOutEnv(t, 2)
	company := env.setupCityLedger(t, "100.00", func(c *models.Company) {
		c.CreditLimit = new(numeric.MustParse("500.00"))
	})
	env.client.Create(factories.ArInvoice, func(a *models.ArInvoice) {
		a.PropertyID, a.CompanyID, a.CreatedBy = env.f.Prop.ID, company.ID, env.f.User.ID
	})
	env.client.Get(env.url).AssertInertia("Stays/Groups/CheckOut").AssertProp(
		"preview.master_settlement.warning",
		fmt.Sprintf("%s is over its credit limit by %s 100.00. The invoice is still issued.", company.Name, env.f.Prop.Currency),
	)
	env.client.PostJSON(env.url, env.cityLedgerRequest()).AssertRedirect(env.url)
	env.assertCityLedgerInvoice(t, company.ID, "100.00")
	env.client.AssertDatabaseMissing("activity_logs", db.Values{"event": "credit.overridden", "subject_id": company.ID})
}

func TestGroupCheckOutCityLedgerWithCollectRefundAndMove(t *testing.T) {
	env := setupGroupCheckOutEnv(t, 4)
	company := env.setupCityLedger(t, "", nil)
	env.charge(t, env.folios[1].ID, "45.00", "gc-ar-collect")
	env.deposit(t, env.stays[2].ID, "100.00", "gc-ar-deposit")
	env.charge(t, env.folios[3].ID, "80.00", "gc-ar-move")
	deposit, err := model.Query[models.Payment]().WhereEq("folio_id", env.folios[2].ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	body := env.cityLedgerRequest()
	body.Rows[1].Choice, body.Rows[1].Amount = ledger.GroupChoiceCollect, "45.00"
	body.Rows[2].Choice, body.Rows[2].Amount = ledger.GroupChoiceRefund, "100.00"
	body.Rows[3].Choice = ledger.GroupChoiceMove
	env.client.PostJSON(env.url, body).AssertRedirect(env.url)
	env.assertCityLedgerInvoice(t, company.ID, "80.00")
	env.client.AssertDatabaseHas("payments", db.Values{"folio_id": env.folios[1].ID, "purpose": "settlement", "amount": "45.00"})
	env.client.AssertDatabaseHas("payments", db.Values{"folio_id": env.folios[2].ID, "refund_of_id": deposit.ID, "amount": "100.00"})
	env.client.AssertDatabaseMissing("payments", db.Values{"folio_id": env.master.ID})
}

func TestGroupCheckOutCityLedgerPermissionsAndPropertyScope(t *testing.T) {
	env := setupGroupCheckOutEnv(t, 2)
	env.setupCityLedger(t, "80.00", nil)
	operator := fixtures.CreateStaffWithRole(t, env.client, env.f.Prop, models.RoleOperations)
	env.client.ActingAs(&operator).Get(env.url).AssertInertia("Stays/Groups/CheckOut").AssertProp("preview.master_settlement", nil)
	env.client.ActingAs(&operator).PostJSON(env.url, env.cityLedgerRequest()).
		AssertInvalidMessage("check_out", "You do not have permission to send the Master folio to the City ledger.")

	other := env.client.Create(factories.Property)
	owner := fixtures.CreateStaffWithRole(t, env.client, other, models.RoleOwner)
	audit := models.BusinessDate{PropertyID: other.ID, Date: other.BusinessDate, Status: models.BusinessDateAuditing, OpenedAt: date.Now(env.client.Context())}
	if err := model.Create(env.client.Context(), &audit); err != nil {
		t.Fatal(err)
	}
	otherURL := fmt.Sprintf("/p/%s/stay-groups/%d/check-out", other.Code, env.group.ID)
	env.client.ActingAs(&owner).Get(otherURL).AssertNotFound()
	env.client.ActingAs(&owner).PostJSON(otherURL, env.cityLedgerRequest()).AssertNotFound()
	env.assertCityLedgerRollback()
}

func TestGroupCheckOutCityLedgerRollsBack(t *testing.T) {
	t.Run("second row holds an unsettled balance", func(t *testing.T) {
		env := setupGroupCheckOutEnv(t, 3)
		env.setupCityLedger(t, "80.00", nil)
		env.charge(t, env.folios[0].ID, "45.00", "gc-ar-first")
		env.charge(t, env.folios[1].ID, "60.00", "gc-ar-second")
		body := env.cityLedgerRequest()
		body.Rows[0].Choice, body.Rows[0].Amount = ledger.GroupChoiceCollect, "45.00"
		env.client.PostJSON(env.url, body).AssertInvalidMessage("check_out", "60.00")
		env.assertCityLedgerRollback()
		if got := folioBalance(t, env.client, env.folios[0].ID); got != "45.00" {
			t.Fatalf("first folio balance = %s, want 45.00", got)
		}
	})

	t.Run("another unit is still in house", func(t *testing.T) {
		env := setupGroupCheckOutEnv(t, 3)
		env.setupCityLedger(t, "80.00", nil)
		env.charge(t, env.folios[0].ID, "45.00", "gc-ar-partial")
		body := env.cityLedgerRequest()
		body.Rows = body.Rows[:2]
		body.Rows[0].Choice, body.Rows[0].Amount = ledger.GroupChoiceCollect, "45.00"
		env.client.PostJSON(env.url, body).AssertInvalidMessage("check_out", "is still in-house. Check out all units first.")
		env.assertCityLedgerRollback()
	})

	t.Run("scheduled charges still route to Master", func(t *testing.T) {
		env := setupGroupCheckOutEnv(t, 3)
		env.setupCityLedger(t, "80.00", nil)
		later := &env.stays[2]
		later.Status, later.CheckedInAt = models.StayConfirmed, nil
		if err := model.Save(env.client.Context(), later); err != nil {
			t.Fatal(err)
		}
		body := env.cityLedgerRequest()
		body.Rows = body.Rows[:2]
		env.client.PostJSON(env.url, body).AssertInvalidMessage("check_out", "This folio still receives scheduled charges.")
		env.assertCityLedgerRollback()
	})
}

func TestGroupCheckOutCityLedgerRequiresPositiveMasterBalance(t *testing.T) {
	env := setupGroupCheckOutEnv(t, 2)
	env.setupCityLedger(t, "", nil)
	env.client.PostJSON(env.url, env.cityLedgerRequest()).
		AssertInvalidMessage("check_out", "The folio needs a positive balance to settle to the city ledger.")
	env.assertCityLedgerRollback()
}

func (e gcEnv) setupCityLedger(t *testing.T, balance string, configure func(*models.Company)) models.Company {
	t.Helper()
	ctx := e.client.Context()
	company := e.client.Create(factories.Company.For("property", e.f.Prop), func(c *models.Company) {
		c.Name, c.PaymentTermsDays = "Acme Sdn Bhd", new(30)
		if configure != nil {
			configure(c)
		}
	})
	if _, err := db.Exec(ctx, "update folios set payer_company_id = ?, payer_guest_id = null where property_id = ? and id = ?", company.ID, e.f.Prop.ID, e.master.ID); err != nil {
		t.Fatal(err)
	}
	businessDate := models.BusinessDate{PropertyID: e.f.Prop.ID, Date: e.f.Prop.BusinessDate, Status: models.BusinessDateOpen, OpenedAt: date.Now(ctx)}
	if err := model.Create(ctx, &businessDate); err != nil {
		t.Fatal(err)
	}
	if balance != "" {
		e.charge(t, e.master.ID, balance, "gc-ar-master")
	}
	return company
}

func (e gcEnv) cityLedgerRequest() ledger.GroupCheckOutInput {
	rows := make([]ledger.GroupCheckOutRowInput, len(e.stays))
	for i, stay := range e.stays {
		rows[i].StayID = stay.ID
	}
	return ledger.GroupCheckOutInput{IdempotencyKey: "gc-ar-save", Rows: rows, SettleMaster: true}
}

func (e gcEnv) assertCityLedgerInvoice(t *testing.T, companyID int64, amount string) models.ArInvoice {
	t.Helper()
	invoice, err := model.Query[models.ArInvoice]().WhereEq("property_id", e.f.Prop.ID).WhereEq("folio_id", e.master.ID).First(e.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if invoice.CompanyID != companyID || invoice.Amount.String() != amount || invoice.Status != models.ArInvoiceOpen {
		t.Fatalf("unexpected invoice: %+v", invoice)
	}
	e.client.AssertDatabaseHas("folios", db.Values{"id": e.master.ID, "status": "closed", "invoice_number": invoice.Number})
	e.client.AssertDatabaseHas("folio_lines", db.Values{
		"folio_id": e.master.ID, "kind": "payment", "amount": "-" + amount, "source_type": "city_ledger", "source_id": invoice.ID,
		"idempotency_key": fmt.Sprintf("city-ledger:%d:1", e.master.ID),
	})
	for _, stay := range e.stays {
		e.client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": "checked_out"})
	}
	return invoice
}

func (e gcEnv) assertCityLedgerRollback() {
	e.client.AssertDatabaseCount("payments", 0)
	e.client.AssertDatabaseMissing("ar_invoices", db.Values{"folio_id": e.master.ID})
	e.client.AssertDatabaseMissing("folio_lines", db.Values{"folio_id": e.master.ID, "source_type": "city_ledger"})
	e.client.AssertDatabaseHas("folios", db.Values{"id": e.master.ID, "status": "open", "invoice_number": nil})
	for _, stay := range e.stays {
		e.client.AssertDatabaseHas("stays", db.Values{"id": stay.ID, "status": stay.Status})
	}
	e.client.AssertDatabaseMissing("activity_logs", db.Values{"event": "reservation.group_checked_out", "subject_id": e.group.ID})
}
