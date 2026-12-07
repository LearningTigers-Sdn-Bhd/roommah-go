package fixtures

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

type StayFixture struct {
	Prop     models.Property
	User     models.User
	UnitType models.UnitType
	UnitA    models.Unit
	UnitB    models.Unit
	Plan     models.RatePlan
	tax      models.Tax
}

func CreateStayFixture(client *laraveltest.Client) StayFixture {
	prop := client.Create(factories.Property)
	user := client.Create(factories.OwnerOf(prop))
	ut := client.Create(factories.UnitType.For("property", prop))
	unitA := client.Create(factories.Unit.For("property", prop).For("unit_type", ut), func(u *models.Unit) {
		u.Name = "A-101"
	})
	unitB := client.Create(factories.Unit.For("property", prop).For("unit_type", ut), func(u *models.Unit) {
		u.Name = "A-102"
	})
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut), func(p *models.RatePlan) {
		p.NightlyRate = numeric.MustParse("300.00")
	})
	tax := client.Create(factories.Tax.For("property", prop))
	if err := linkTax(client.Context(), prop.ID, tax.ID, UnitAndFeeCodes); err != nil {
		panic(err)
	}

	return StayFixture{Prop: prop, User: user, UnitType: ut, UnitA: unitA, UnitB: unitB, Plan: plan, tax: tax}
}

func CreateBookedStay(t *testing.T, fx StayFixture, arrival, departure date.Date, client *laraveltest.Client) models.Stay {
	t.Helper()
	stay, err := ledger.CreateStay(client.Context(), &fx.Prop, &fx.User, ledger.CreateStayInput{
		UnitTypeID:    fx.UnitType.ID,
		UnitID:        new(fx.UnitA.ID),
		RatePlanID:    fx.Plan.ID,
		ArrivalDate:   arrival,
		DepartureDate: departure,
		Adults:        2,
		GuestName:     "Aisyah Wong",
	})
	if err != nil {
		t.Fatal(err)
	}
	return stay
}
