package ledger_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

type crossPropWorld struct {
	seller, partner     models.Property
	owner, sellerOnly   models.User
	sellerUT, partnerUT models.UnitType
	pkg, compPlan       models.RatePlan
}

func setupCrossPropertyPackageWorld(t *testing.T, client *laraveltest.Client) crossPropWorld {
	t.Helper()
	ctx := client.Context()
	seller := client.Create(factories.Property.State(func(_ *factory.Faker, p *models.Property) {
		p.Name, p.BusinessDate = "Seller Lodge", pkgDate(2026, 6, 10)
	}))
	partner := client.Create(factories.Property.State(func(_ *factory.Faker, p *models.Property) {
		p.Name, p.BusinessDate = "Partner Island", pkgDate(2026, 6, 10)
	}))
	owner := fixtures.CreateStaffWithRole(t, client, seller, models.RoleOwner)
	sellerOnly := fixtures.CreateStaffWithRole(t, client, seller, models.RoleManager)
	_ = access.SeedCatalogues(ctx, &seller)
	_ = access.SeedCatalogues(ctx, &partner)
	_ = access.SeedDefaultRoles(ctx, &partner)
	grp, _ := access.CreatePropertyGroup(ctx, &owner, "Group A")
	_ = access.AddPropertyToGroup(ctx, &owner, &seller, grp.ID)
	_ = access.AddPropertyToGroup(ctx, &owner, &partner, grp.ID)
	seller.PropertyGroupID, partner.PropertyGroupID = new(grp.ID), new(grp.ID)
	if _, err := db.Exec(ctx, `
		insert into property_memberships (property_id, user_id, role_id, created_at, updated_at)
		select ?, ?, r.id, now(), now() from roles r where r.property_id = ? and r.default_role = 'owner'
	`, partner.ID, owner.ID, partner.ID); err != nil {
		t.Fatal(err)
	}
	src := models.BookingSource{PropertyID: partner.ID, Name: "Direct", Type: models.SourceDirect, IsActive: true}
	if err := model.Create(ctx, &src); err != nil {
		t.Fatal(err)
	}
	sUT := client.Create(factories.UnitType.For("property", seller))
	client.Create(factories.Unit.For("property", seller).For("unit_type", sUT))
	pUT := client.Create(factories.UnitType.For("property", partner))
	client.Create(factories.Unit.For("property", partner).For("unit_type", pUT))

	pkg, err := inventory.CreateRatePlan(ctx, &seller, &owner, inventory.RatePlanInput{
		Name: "Combo 4N", PricingBasis: models.PricingPackage, UnitTypeIDs: []int64{sUT.ID},
		Package: inventory.PackageRateSettings{FixedNights: new(2), PackageUnit: new(models.PackageUnitPerGuest)},
	})
	if err != nil {
		t.Fatal(err)
	}
	comp, err := inventory.CreateRatePlan(ctx, &partner, &owner, inventory.RatePlanInput{
		Name: "Package Comp", PricingBasis: models.PricingPerUnit, IsComplimentary: true, UnitTypeIDs: []int64{pUT.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := inventory.SavePackagePricing(ctx, &seller, &owner, pkg.ID, []inventory.PackagePriceInput{
		{UnitTypeID: new(sUT.ID), ArrivalFrom: pkgDate(2026, 6, 1), ArrivalTo: pkgDate(2026, 6, 30), Amount: numeric.MustParse("700.00")},
	}, models.AllWeekdays()); err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.SaveRatePlanPackageLegs(ctx, &seller, &owner, pkg.ID, []inventory.PackageLegInput{
		{PropertyID: new(seller.ID), DefaultNights: 2},
		{PropertyID: new(partner.ID), PartnerRatePlanID: new(comp.ID), DefaultNights: 2},
		{ThirdPartyName: new("City Hotel"), DefaultNights: 1},
	}); err != nil {
		t.Fatal(err)
	}
	return crossPropWorld{seller, partner, owner, sellerOnly, sUT, pUT, pkg, comp}
}

func TestCrossPropertyPackageBookingRollbackAndCancelLinked(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	w := setupCrossPropertyPackageWorld(t, client)

	input := ledger.CreatePackageBookingInput{
		RatePlanID: w.pkg.ID, GuestName: "Mei Lin", GuestEmail: new("mei@example.com"),
		Remarks: map[models.RemarkKind]string{models.RemarkDietary: "Vegetarian"},
		Legs: []ledger.PackageBookingLegInput{
			{PropertyID: new(w.seller.ID), ArrivalDate: pkgDate(2026, 6, 10), DepartureDate: pkgDate(2026, 6, 12), Lines: []inventory.PackageLineInput{{UnitTypeID: w.sellerUT.ID, Adults: 2}}},
			{PropertyID: new(w.partner.ID), ArrivalDate: pkgDate(2026, 6, 12), DepartureDate: pkgDate(2026, 6, 14), Lines: []inventory.PackageLineInput{{UnitTypeID: w.partnerUT.ID, Adults: 2}}},
			{HotelName: new("City Hotel"), ConfirmationNumber: new("EXT-77"), ArrivalDate: pkgDate(2026, 6, 14), DepartureDate: pkgDate(2026, 6, 15)},
		},
	}
	if _, err := ledger.CreatePackageBooking(ctx, &w.seller, &w.sellerOnly, input); !errors.Is(err, ledger.ErrPartnerAccessDenied) {
		t.Fatalf("expected partner access denied, got %v", err)
	}
	client.AssertDatabaseCount("stays", 0)

	badOver := input
	badOver.OverrideTotal = new(numeric.MustParse("1300.00"))
	if _, err := ledger.CreatePackageBooking(ctx, &w.seller, &w.owner, badOver); !errors.Is(err, ledger.ErrReasonRequired) {
		t.Fatalf("expected reason required, got %v", err)
	}
	badOver.OverrideReason = new("Agreed price")
	if _, err := ledger.CreatePackageBooking(ctx, &w.seller, &w.owner, badOver); !errors.Is(err, ledger.ErrPackageOverrideDenied) {
		t.Fatalf("expected override permission refusal, got %v", err)
	}
	res, err := ledger.CreatePackageBooking(ctx, &w.seller, &w.owner, input)
	if err != nil || len(res.Partners) != 1 {
		t.Fatalf("package booking failed: %+v, err=%v", res, err)
	}
	sNights, _ := model.Query[models.StayNight]().WhereEq("stay_id", res.Seller.ID).Get(ctx)
	pNights, _ := model.Query[models.StayNight]().WhereEq("stay_id", res.Partners[0].ID).Get(ctx)
	if sNights[0].Amount.Add(sNights[1].Amount).String() != "1400.00" || pNights[0].Amount.String() != "0.00" {
		t.Fatalf("unexpected totals seller=%+v partner=%+v", sNights, pNights)
	}
	client.AssertDatabaseCount("package_stays", 2)
	client.AssertDatabaseCount("package_external_legs", 1)
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "package.booked", "subject_id": res.Seller.ID})

	client.ActingAs(&w.owner).Get(fmt.Sprintf("/p/%s/stays/%d", w.seller.Code, res.Seller.ID)).AssertOK().AssertProp("packageCard.packageName", "Combo 4N")
	client.ActingAs(&w.owner).Get(fmt.Sprintf("/p/%s/stays", w.seller.Code)).AssertOK().AssertProp("stays.0.packageTag.packageName", "Combo 4N")

	client.ActingAs(&w.sellerOnly).
		PostJSON(fmt.Sprintf("/p/%s/stays/%d/package/cancel-linked", w.seller.Code, res.Seller.ID), map[string]any{"linked_stay_id": res.Partners[0].ID}).
		AssertStatus(http.StatusNotFound)
	card, err := ledger.BuildStayPackageCard(ctx, &w.seller, &w.sellerOnly, res.Seller.ID)
	if err != nil || card == nil || len(card.Stays) != 2 {
		t.Fatalf("seller-only staff must see just the seller and external hotel: %+v, err=%v", card, err)
	}

	if err := ledger.CancelLinkedPackageStay(ctx, &w.seller, &w.sellerOnly, res.Seller.ID, res.Partners[0].ID, ""); !errors.Is(err, ledger.ErrPartnerAccessDenied) {
		t.Fatalf("expected partner access denied on cancel, got %v", err)
	}
	if err := ledger.CancelLinkedPackageStay(ctx, &w.partner, &w.owner, res.Partners[0].ID, res.Seller.ID, ""); !errors.Is(err, ledger.ErrPackageStayNotPartner) {
		t.Fatalf("expected seller stay refused on cancel, got %v", err)
	}
	if err := ledger.CancelLinkedPackageStay(ctx, &w.seller, &w.owner, res.Seller.ID, res.Partners[0].ID, "Changed plans"); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("stays", db.Values{"id": res.Partners[0].ID, "status": "cancelled"})
	client.AssertDatabaseHas("activity_logs", db.Values{"event": "package.linked_stay_cancelled", "subject_id": res.Seller.ID})
}

func TestCrossPropertyPackageRefusesPartnerThatIsNotLive(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	w := setupCrossPropertyPackageWorld(t, client)
	if _, err := db.Exec(ctx, "update properties set status = 'onboarding' where id = ?", w.partner.ID); err != nil {
		t.Fatal(err)
	}

	input := ledger.CreatePackageBookingInput{
		RatePlanID: w.pkg.ID, GuestName: "Mei Lin",
		Legs: []ledger.PackageBookingLegInput{
			{PropertyID: new(w.seller.ID), ArrivalDate: pkgDate(2026, 6, 10), DepartureDate: pkgDate(2026, 6, 12), Lines: []inventory.PackageLineInput{{UnitTypeID: w.sellerUT.ID, Adults: 2}}},
			{PropertyID: new(w.partner.ID), ArrivalDate: pkgDate(2026, 6, 12), DepartureDate: pkgDate(2026, 6, 14), Lines: []inventory.PackageLineInput{{UnitTypeID: w.partnerUT.ID, Adults: 2}}},
		},
	}
	if _, err := ledger.CreatePackageBooking(ctx, &w.seller, &w.owner, input); !errors.Is(err, ledger.ErrPartnerNotInPackage) {
		t.Fatalf("expected a partner still in setup to be refused, got %v", err)
	}
	client.AssertDatabaseCount("stays", 0)
}
