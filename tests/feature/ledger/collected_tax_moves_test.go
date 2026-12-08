package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

type collectedTaxEnv struct {
	client  *laraveltest.Client
	f       fixtures.StayFixture
	company models.Company
	group   models.StayGroup
	master  models.Folio
	stay    models.Stay
	tax     models.Tax
	url     string
}

// setupCollectedTaxEnv mirrors Estatell CollectedTaxPayerTest: foreign guest, 2 nights at 300.00 on a company Master folio, RM10 flat collect-at-check-in tourism tax.
func setupCollectedTaxEnv(t *testing.T, companyPaysTax bool) collectedTaxEnv {
	t.Helper()
	client, f, guest, base := groupBookingFixture(t)
	if _, err := db.Exec(client.Context(), "delete from taxes where property_id = ?", f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	tax := models.Tax{
		PropertyID: f.Prop.ID, Name: "Tourism tax", Code: "TTX",
		RateType: models.TaxRateFlat, Rate: numeric.MustParse("10.00"),
		ForeignGuestsOnly: true, CollectAtCheckIn: true, Enabled: true,
	}
	if err := model.Create(client.Context(), &tax); err != nil {
		t.Fatal(err)
	}
	fixtures.LinkTax(t, client, f.Prop.ID, tax.ID, "unit_revenue")
	company := models.Company{
		PropertyID: f.Prop.ID, Name: "Borneo Trails", Status: models.CompanyActive,
		DirectBillEnabled: true, PaysCollectedTaxes: companyPaysTax,
	}
	if err := model.Create(client.Context(), &company); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update guests set nationality_code = 'CN' where id = ?", guest.ID); err != nil {
		t.Fatal(err)
	}
	in, out := f.Prop.BusinessDate, f.Prop.BusinessDate.AddDays(2)
	group, err := ledger.CreateStayGroup(client.Context(), &f.Prop, &f.User, ledger.CreateStayGroupInput{
		BookerID: guest.ID, BillingMode: models.BillingMasterPays, CompanyID: &company.ID,
		Units: []ledger.CreateStayInput{{
			UnitTypeID: f.UnitType.ID, UnitID: &f.UnitA.ID, RatePlanID: f.Plan.ID,
			GuestID: &guest.ID, ArrivalDate: in, DepartureDate: out, Adults: 2,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	master, err := model.Query[models.Folio]().WhereEq("property_id", f.Prop.ID).WhereEq("master_stay_group_id", group.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", f.Prop.ID).WhereEq("stay_group_id", group.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update stay_nights set base_amount = 300.00, amount = 300.00 where stay_id = ?", stay.ID); err != nil {
		t.Fatal(err)
	}
	return collectedTaxEnv{
		client: client, f: f, company: company, group: group, master: master, stay: stay, tax: tax,
		url: fmt.Sprintf("%s/%d", base, group.ID),
	}
}

func (e *collectedTaxEnv) postBothNights(t *testing.T) (models.Folio, []models.FolioLine) {
	t.Helper()
	if _, err := ledger.PostNightCharge(e.client.Context(), &e.f.Prop, &e.f.User, e.stay.ID, new(e.f.Prop.BusinessDate)); err != nil {
		t.Fatal(err)
	}
	nextDay := e.f.Prop.BusinessDate.AddDays(1)
	if _, err := db.Exec(e.client.Context(), "update properties set business_date = ? where id = ?", nextDay, e.f.Prop.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(e.client.Context(), "insert into business_dates (property_id, date, status) values (?, ?, 'open') on conflict do nothing", e.f.Prop.ID, nextDay); err != nil {
		t.Fatal(err)
	}
	e.f.Prop.BusinessDate = nextDay
	if _, err := ledger.PostNightCharge(e.client.Context(), &e.f.Prop, &e.f.User, e.stay.ID, new(nextDay)); err != nil {
		t.Fatal(err)
	}
	unitFolio, err := model.Query[models.Folio]().WhereEq("property_id", e.f.Prop.ID).WhereEq("stay_id", e.stay.ID).First(e.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	taxes, err := model.Query[models.FolioLine]().WhereEq("folio_id", unitFolio.ID).WhereEq("kind", models.TransactionTax).OrderBy("id").Get(e.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return unitFolio, taxes
}

func TestCollectedTaxRoutesToGuestAndMovesToRoomFolio(t *testing.T) {
	env := setupCollectedTaxEnv(t, false)
	unitFolio, taxes := env.postBothNights(t)
	if len(taxes) != 2 {
		t.Fatalf("guest folio taxes = %d, want 2", len(taxes))
	}
	if got := folioBalance(t, env.client, env.master.ID); got != "600.00" {
		t.Fatalf("master balance = %s, want 600.00", got)
	}
	if got := folioBalance(t, env.client, unitFolio.ID); got != "20.00" {
		t.Fatalf("unit folio balance = %s, want 20.00", got)
	}

	// Refuses moving collected tax to a folio other than its room line's folio.
	payer := env.client.Create(factories.Guest.For("property", env.f.Prop))
	if err := ledger.CreateThirdPartyFolio(env.client.Context(), &env.f.Prop, &env.f.User, env.group.ID, &payer.ID, nil); err != nil {
		t.Fatal(err)
	}
	third, err := model.Query[models.Folio]().WhereEq("property_id", env.f.Prop.ID).WhereEq("third_party_stay_group_id", env.group.ID).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	env.client.PostJSON(env.url+"/folio-moves", map[string]any{
		"target_folio_id": third.ID, "line_ids": []int64{taxes[0].ID},
	}).AssertInvalid("folio")

	// Move both collected taxes to master under their room lines in one transfer group.
	env.client.PostJSON(env.url+"/folio-moves", map[string]any{
		"target_folio_id": env.master.ID, "line_ids": []int64{taxes[0].ID, taxes[1].ID},
	}).AssertRedirect(env.url + "/folios")
	if got := folioBalance(t, env.client, env.master.ID); got != "620.00" {
		t.Fatalf("master balance after move = %s, want 620.00", got)
	}
	if got := folioBalance(t, env.client, unitFolio.ID); got != "0.00" {
		t.Fatalf("unit folio balance after move = %s, want 0.00", got)
	}
	// Repeat is refused.
	env.client.PostJSON(env.url+"/folio-moves", map[string]any{
		"target_folio_id": env.master.ID, "line_ids": []int64{taxes[0].ID},
	}).AssertInvalid("folio")

	// Reversing one room night also reverses its moved tax -> master drops from 620.00 to 310.00.
	room, err := model.Find[models.FolioLine](env.client.Context(), *taxes[0].ParentLineID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.ReverseFolioLineByID(env.client.Context(), &env.f.Prop, &env.f.User, env.master.ID, room.ID); err != nil {
		t.Fatal(err)
	}
	if got := folioBalance(t, env.client, env.master.ID); got != "310.00" {
		t.Fatalf("master balance after reversing room line = %s, want 310.00", got)
	}
}

func TestUndoCollectedTaxMoveRestoresGuestFolioAndRefusesRegularTax(t *testing.T) {
	env := setupCollectedTaxEnv(t, false)
	unitFolio, taxes := env.postBothNights(t)
	env.client.PostJSON(env.url+"/folio-moves", map[string]any{
		"target_folio_id": env.master.ID, "line_ids": []int64{taxes[0].ID, taxes[1].ID},
	}).AssertRedirect(env.url + "/folios")

	copies, err := model.Query[models.FolioLine]().WhereEq("folio_id", env.master.ID).WhereEq("kind", models.TransactionTax).
		WhereNull("reversal_of_id").OrderBy("id").Get(env.client.Context())
	if err != nil || len(copies) != 2 {
		t.Fatalf("moved copies = %d, err = %v", len(copies), err)
	}
	undoURL := fmt.Sprintf("%s/folios/%d/lines/%d/tax-move/undo", env.url, env.master.ID, copies[0].ID)
	env.client.PostJSON(undoURL, map[string]any{}).AssertRedirect(env.url + "/folios")
	if got := folioBalance(t, env.client, env.master.ID); got != "600.00" {
		t.Fatalf("master balance after undo = %s, want 600.00", got)
	}
	if got := folioBalance(t, env.client, unitFolio.ID); got != "20.00" {
		t.Fatalf("unit balance after undo = %s, want 20.00", got)
	}
	env.client.AssertDatabaseHas("activity_logs", db.Values{"property_id": env.f.Prop.ID, "event": "folio.collected_tax_move_undone"})

	// Undoing a second line from the same already-undone move is refused.
	secondUndo := fmt.Sprintf("%s/folios/%d/lines/%d/tax-move/undo", env.url, env.master.ID, copies[1].ID)
	env.client.PostJSON(secondUndo, map[string]any{}).AssertInvalid("folio")

	// The restored taxes on the guest folio can move back to master again.
	restored, err := db.Select[models.FolioLine](env.client.Context(), `
		select l.* from folio_lines l where l.folio_id = ? and l.kind = 'tax' and l.reversal_of_id is null
			and not exists (select 1 from folio_lines r where r.reversal_of_id = l.id) order by l.id
	`, unitFolio.ID)
	if err != nil || len(restored) != 2 {
		t.Fatalf("restored taxes = %d, err = %v", len(restored), err)
	}
	env.client.PostJSON(env.url+"/folio-moves", map[string]any{
		"target_folio_id": env.master.ID, "line_ids": []int64{restored[0].ID, restored[1].ID},
	}).AssertRedirect(env.url + "/folios")
	if got := folioBalance(t, env.client, env.master.ID); got != "620.00" {
		t.Fatalf("master balance after re-move = %s, want 620.00", got)
	}
}

func TestCompanyPayingCollectedTaxesKeepsTaxOnMasterAndRefusesUndo(t *testing.T) {
	env := setupCollectedTaxEnv(t, true)
	if _, err := ledger.PostNightCharge(env.client.Context(), &env.f.Prop, &env.f.User, env.stay.ID, new(env.f.Prop.BusinessDate)); err != nil {
		t.Fatal(err)
	}
	taxLine, err := model.Query[models.FolioLine]().WhereEq("folio_id", env.master.ID).WhereEq("kind", models.TransactionTax).First(env.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	env.client.AssertDatabaseMissing("folios", db.Values{"property_id": env.f.Prop.ID, "stay_id": env.stay.ID})
	undoURL := fmt.Sprintf("%s/folios/%d/lines/%d/tax-move/undo", env.url, env.master.ID, taxLine.ID)
	env.client.PostJSON(undoURL, map[string]any{}).AssertInvalid("folio")
}
