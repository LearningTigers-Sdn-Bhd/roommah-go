package ledger_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/ledger"
	"app/models"
)

func TestAgentBillBreakdown(t *testing.T) {
	for _, companyPaysTax := range []bool{false, true} {
		t.Run(fmt.Sprintf("company pays tax %t", companyPaysTax), func(t *testing.T) {
			env := setupCollectedTaxEnv(t, companyPaysTax)
			item, err := access.CreateChargeItem(env.client.Context(), &env.f.Prop, &env.f.User, access.ChargeItemInput{
				Name: "Jetty Fee", Code: "JETTY", Category: models.CatFee, DefaultAmount: new(numeric.MustParse("10.00")),
				ChargingUnit: models.ChargingPerItem, Active: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			addOn := models.StayAddOn{StayID: env.stay.ID, ChargeItemID: item.ID, Quantity: 2, UnitAmount: numeric.MustParse("10.00")}
			if err := model.Create(env.client.Context(), &addOn); err != nil {
				t.Fatal(err)
			}

			assertBill := func(agent, guest string, qty int) {
				t.Helper()
				bill, err := ledger.BuildAgentBill(env.client.Context(), &env.f.Prop, env.group)
				if err != nil {
					t.Fatal(err)
				}
				if bill.Agent.Total.String() != agent || bill.Guest.Total.String() != guest ||
					len(bill.Agent.Lines) == 0 || bill.Agent.Lines[0].Label != "Unit nights" || bill.Agent.Lines[0].Quantity != qty ||
					len(bill.Guest.Lines) == 0 || bill.Guest.Lines[0].Amount.String() != "20.00" {
					t.Fatalf("bill = %+v, want agent %s, guest %s, and %d unit nights", bill, agent, guest, qty)
				}
			}
			agent, guest := "600.00", "40.00"
			if companyPaysTax {
				agent, guest = "620.00", "20.00"
			}
			assertBill(agent, guest, 2)
			env.client.Get(env.url).AssertInertia("Stays/Groups/Show").
				AssertProp("agentBill.agent.total", agent).AssertProp("agentBill.guest.total", guest)

			if _, err := ledger.PostNightCharge(env.client.Context(), &env.f.Prop, &env.f.User, env.stay.ID, new(env.f.Prop.BusinessDate)); err != nil {
				t.Fatal(err)
			}
			assertBill(agent, guest, 2)
			room, err := model.Query[models.FolioLine]().WhereEq("folio_id", env.master.ID).WhereEq("kind", models.TransactionCharge).First(env.client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ledger.ReverseFolioLineByID(env.client.Context(), &env.f.Prop, &env.f.User, env.master.ID, room.ID); err != nil {
				t.Fatal(err)
			}
			if companyPaysTax {
				assertBill("310.00", "20.00", 1)
			} else {
				assertBill("300.00", "30.00", 1)
			}
		})
	}
}
