package seeders

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/inventory"
	"app/actions/onboarding"
	"app/features"
	"app/models"
)

const (
	BookingScenariosPropertyName = "Kinabalu Hostel & Suites"
	BookingScenariosDaysBack     = 7
	bookingScenariosPassword     = "12345678"
)

type scenarioUnitTypeDef struct {
	name, desc, group string
	sellUnit          models.SellUnit
	numbers           []string
	base, adults      int
	children          int
	weekday, weekend  string
}

var scenarioUnitTypes = []scenarioUnitTypeDef{
	{"Standard Double", "Double room on the first floor.", "First Floor", models.SellUnitUnit, []string{"101", "102", "103", "104", "105", "106", "107", "108", "109", "110"}, 2, 3, 1, "150.00", "172.00"},
	{"Deluxe Twin", "Twin room with a view of Mount Kinabalu.", "Second Floor", models.SellUnitUnit, []string{"201", "202", "203", "204", "205", "206", "207", "208"}, 2, 3, 1, "210.00", "241.00"},
	{"Family Suite", "Two bedrooms for a family of up to six.", "Third Floor", models.SellUnitUnit, []string{"301", "302"}, 4, 5, 3, "380.00", "437.00"},
	{"6-Bed Dorm", "Mixed dorm with six bunk beds and lockers.", "Dorm", models.SellUnitBed, []string{"D1"}, 1, 1, 0, "45.00", "52.00"},
}

type scenarioBench struct {
	property    models.Property
	owner       models.User
	firstDate   date.Date
	unitTypes   map[string]models.UnitType
	plans       map[string]models.RatePlan
	items       map[string]models.ChargeItem
	company     models.Company
	guests      []models.Guest
	guestCursor int
	srcCursor   int
	singles     map[string]models.Stay
	groups      map[string]models.StayGroup
}

func RunBookingScenarios(ctx context.Context) error {
	exists, err := model.Query[models.Property]().WhereEq("name", BookingScenariosPropertyName).Exists(ctx)
	if err != nil || exists {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		b := &scenarioBench{
			unitTypes: map[string]models.UnitType{},
			plans:     map[string]models.RatePlan{},
			items:     map[string]models.ChargeItem{},
			singles:   map[string]models.Stay{},
			groups:    map[string]models.StayGroup{},
		}
		return b.seed(ctx)
	})
}

func (b *scenarioBench) seed(ctx context.Context) error {
	steps := []func(context.Context) error{
		b.setupPropertyAndStaff, b.setupTaxes, b.setupChargeItems, b.setupInventory,
		b.setupRatePlans, b.setupCompany, b.setupGuests,
		b.seedSingles, b.seedGroups, b.seedDormBeds, b.rollForward,
	}
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (b *scenarioBench) setupPropertyAndStaff(ctx context.Context) error {
	kind := models.PropertyHotel
	prop, err := onboarding.CreateProperty(ctx, nil, onboarding.CreatePropertyInput{
		Name: BookingScenariosPropertyName, PropertyType: &kind, CountryCode: "MY", Currency: "MYR", Prefix: "KH",
	})
	if err != nil {
		return err
	}
	b.property = prop
	if err := b.seedStaffAccounts(ctx); err != nil {
		return err
	}
	if err := feature.For(&b.property).Activate(ctx, features.BedRoomTypes); err != nil {
		return err
	}
	if err := onboarding.UpdatePropertyAndSettings(ctx, &b.owner, &b.property, onboarding.UpdatePropertyInput{
		Name: BookingScenariosPropertyName, PropertyType: &kind,
		AddressLine1: new("Jalan Gaya"), City: new("Kota Kinabalu"),
		ContactEmail: new("hello@kinabalu-hostel.test"), ContactPhone: new("+6088251234"),
		TimeZone: new("Asia/Kuala_Lumpur"), CheckInTime: "15:00", CheckOutTime: "12:00",
		WeekendNights: models.WeekendFriSat, DefaultLocale: models.LocaleEnglish,
		AutoAssignUnits: new(true), MissedArrivalPolicy: new(models.MissedArrivalMarkNoShow),
	}); err != nil {
		return err
	}
	today, err := onboarding.CurrentPropertyLocalDate(ctx, b.property.ID)
	if err != nil {
		return err
	}
	b.firstDate = today.AddDays(-BookingScenariosDaysBack)
	b.property, err = onboarding.OpenProvisionedProperty(ctx, b.property.ID, b.firstDate)
	return err
}

func (b *scenarioBench) seedStaffAccounts(ctx context.Context) error {
	accounts := []struct {
		role        models.DefaultRole
		name, email string
	}{
		{models.RoleOwner, "Rahim Owner", "owner@kinabalu-hostel.test"},
		{models.RoleManager, "Angela Manager", "manager@kinabalu-hostel.test"},
		{models.RoleOperations, "Joseph Operations", "operations@kinabalu-hostel.test"},
	}
	for _, a := range accounts {
		role, err := model.Query[models.Role]().WhereEq("property_id", b.property.ID).WhereEq("default_role", a.role).First(ctx)
		if err != nil {
			return err
		}
		var actor *models.User
		if a.role != models.RoleOwner {
			actor = &b.owner
		}
		inv, err := access.InviteStaff(ctx, &b.property, actor, true, a.email, role.ID)
		if err != nil {
			return err
		}
		u, err := access.AcceptStaffInvitation(ctx, inv.PlainToken, a.name, bookingScenariosPassword)
		if err != nil {
			return err
		}
		// .test addresses never receive mail, so a new-device code would lock the demo staff out.
		if _, err := db.Exec(ctx, "update users set email_device_check = false where id = ?", u.ID); err != nil {
			return err
		}
		if a.role == models.RoleOwner {
			b.owner = u
		}
	}
	return nil
}

func (b *scenarioBench) setupTaxes(ctx context.Context) error {
	taxes, err := model.Query[models.Tax]().WhereEq("property_id", b.property.ID).WhereIn("code", []string{"SST", "TTX"}).Get(ctx)
	if err != nil {
		return err
	}
	ids := make([]int64, 0, len(taxes))
	for _, t := range taxes {
		if _, err := access.SetTaxEnabled(ctx, &b.property, &b.owner, t.ID, true); err != nil {
			return err
		}
		ids = append(ids, t.ID)
	}
	return access.SetUnitRevenueTaxes(ctx, &b.property, &b.owner, ids)
}

func (b *scenarioBench) setupChargeItems(ctx context.Context) error {
	defs := []struct {
		name, code, amt string
		unit            models.ChargingUnit
	}{
		{"Breakfast", "BREAKFAST", "18.00", models.ChargingPerGuestNight},
		{"Laundry bag", "LAUNDRY_BAG", "25.00", models.ChargingPerItem},
	}
	for _, d := range defs {
		amt := numeric.MustParse(d.amt)
		item, err := access.CreateChargeItem(ctx, &b.property, &b.owner, access.ChargeItemInput{
			Name: d.name, Code: d.code, Category: models.CatOther,
			DefaultAmount: &amt, ChargingUnit: d.unit, AllowOverride: false, Active: true,
		})
		if err != nil {
			return err
		}
		b.items[d.code] = item
	}
	return nil
}

func (b *scenarioBench) setupInventory(ctx context.Context) error {
	for _, def := range scenarioUnitTypes {
		ut, err := inventory.CreateUnitType(ctx, &b.property, &b.owner, inventory.UnitTypeInput{
			Name: def.name, SellUnit: def.sellUnit, Description: new(def.desc),
			MaxAdults: def.adults, MaxChildren: def.children, BaseOccupancy: def.base,
		})
		if err != nil {
			return err
		}
		grp, err := inventory.CreateUnitGroup(ctx, &b.property, &b.owner, def.group)
		if err != nil {
			return err
		}
		var unitIDs []int64
		for _, num := range def.numbers {
			u, err := inventory.CreateUnit(ctx, &b.property, &b.owner, inventory.UnitInput{
				UnitTypeID: ut.ID, UnitGroupID: new(grp.ID), Name: num,
			})
			if err != nil {
				return err
			}
			unitIDs = append(unitIDs, u.ID)
		}
		if def.sellUnit == models.SellUnitBed {
			beds, err := inventory.GenerateBeds(ctx, &b.property, &b.owner, inventory.GenerateBedsInput{Count: 6, UnitIDs: unitIDs})
			if err != nil || len(beds) != 6 {
				return fmt.Errorf("generate dorm beds: %w", err)
			}
		}
		b.unitTypes[def.name] = ut
	}
	return nil
}

func (b *scenarioBench) setupRatePlans(ctx context.Context) error {
	unitIDs := []int64{b.unitTypes["Standard Double"].ID, b.unitTypes["Deluxe Twin"].ID, b.unitTypes["Family Suite"].ID}
	extraAdult, extraChild := numeric.MustParse("50.00"), numeric.MustParse("25.00")
	roomOnly, err := inventory.CreateRatePlan(ctx, &b.property, &b.owner, inventory.RatePlanInput{
		Name: "Room Only", Description: new("Room only, no meals."), PricingBasis: models.PricingPerUnit,
		NightlyRate: numeric.MustParse("150.00"), ExtraAdultAmount: extraAdult, ExtraChildAmount: extraChild, UnitTypeIDs: unitIDs,
	})
	if err != nil {
		return err
	}
	bnb, err := inventory.CreateRatePlan(ctx, &b.property, &b.owner, inventory.RatePlanInput{
		Name: "Bed & Breakfast", Description: new("Breakfast for every guest."), PricingBasis: models.PricingPerUnit,
		NightlyRate: numeric.MustParse("186.00"), ExtraAdultAmount: extraAdult, ExtraChildAmount: extraChild, UnitTypeIDs: unitIDs,
	})
	if err != nil {
		return err
	}
	dormBed, err := inventory.CreateRatePlan(ctx, &b.property, &b.owner, inventory.RatePlanInput{
		Name: "Dorm Bed", Description: new("One bed in the dorm, no meals."), PricingBasis: models.PricingPerBed,
		NightlyRate: numeric.MustParse("45.00"), UnitTypeIDs: []int64{b.unitTypes["6-Bed Dorm"].ID},
	})
	if err != nil {
		return err
	}
	b.plans["Room Only"], b.plans["Bed & Breakfast"], b.plans["Dorm Bed"] = roomOnly, bnb, dormBed

	if err := b.savePlanRates(ctx, roomOnly, "0.00", []string{"Standard Double", "Deluxe Twin", "Family Suite"}); err != nil {
		return err
	}
	if err := b.savePlanRates(ctx, bnb, "36.00", []string{"Standard Double", "Deluxe Twin", "Family Suite"}); err != nil {
		return err
	}
	if err := b.savePlanRates(ctx, dormBed, "0.00", []string{"6-Bed Dorm"}); err != nil {
		return err
	}
	return b.attachBreakfastAndRestrictions(ctx, roomOnly, bnb)
}

func (b *scenarioBench) savePlanRates(ctx context.Context, plan models.RatePlan, supp string, names []string) error {
	supplement := numeric.MustParse(supp)
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	for _, def := range scenarioUnitTypes {
		if !want[def.name] {
			continue
		}
		entries := make([]inventory.DailyRateEntry, 0, 61)
		for offset := range 61 {
			d := b.firstDate.AddDays(offset)
			base := def.weekday
			if wd := d.Weekday(); wd == time.Friday || wd == time.Saturday {
				base = def.weekend
			}
			amt := numeric.MustParse(base).Add(supplement).Round(2)
			entries = append(entries, inventory.DailyRateEntry{Date: d, Amount: &amt})
		}
		if err := inventory.SaveDailyRates(ctx, &b.property, &b.owner, plan.ID, b.unitTypes[def.name].ID, entries); err != nil {
			return err
		}
	}
	return nil
}

func (b *scenarioBench) attachBreakfastAndRestrictions(ctx context.Context, roomOnly, bnb models.RatePlan) error {
	breakfast, err := model.Query[models.MealPeriod]().WhereEq("property_id", b.property.ID).WhereEq("name", "Breakfast").First(ctx)
	if err != nil {
		return err
	}
	if _, err := inventory.SaveRatePlanInclusions(ctx, &b.property, &b.owner, bnb.ID, []inventory.InclusionInput{{
		ChargeItemID: b.items["BREAKFAST"].ID, MealPeriodID: new(breakfast.ID),
		ChargingUnit: models.ChargingPerGuestNight, Quantity: 1, AllocatedAmount: numeric.MustParse("18.00"),
		StartsOn: models.InclusionStartDayAfterArrival, EndsOn: models.InclusionEndDepartureDay,
	}}); err != nil {
		return err
	}
	return inventory.SaveDailyRates(ctx, &b.property, &b.owner, roomOnly.ID, b.unitTypes["Standard Double"].ID, []inventory.DailyRateEntry{
		{Date: b.day(15), MinStay: new(3)},
	})
}

func (b *scenarioBench) setupCompany(ctx context.Context) error {
	comp, err := access.CreateCompany(ctx, &b.property, &b.owner, access.CreateCompanyInput{
		Name: "Borneo Ventures Sdn Bhd", Type: models.CompanyCorporate,
		ContactEmail: new("travel@borneo-ventures.test"), PaymentTermsDays: new(30), DirectBillEnabled: true,
	})
	if err != nil {
		return err
	}
	b.company = comp
	pct := numeric.MustParse("-10.00")
	corp, err := inventory.CreateDerivedRatePlan(ctx, &b.property, &b.owner, b.plans["Room Only"].ID, "Corporate",
		[]int64{b.unitTypes["Standard Double"].ID, b.unitTypes["Deluxe Twin"].ID},
		inventory.RateAdjustment{Kind: models.DeriveRatePercent, Value: &pct})
	if err != nil {
		return err
	}
	if err := inventory.SetRatePlanCompanyAccess(ctx, b.property.ID, &b.owner, corp.ID, inventory.RatePlanCompanySettings{
		Access: models.RatePlanSelectedCompanies,
	}); err != nil {
		return err
	}
	if err := inventory.AddRatePlanCompanies(ctx, b.property.ID, &b.owner, corp.ID, []int64{comp.ID}); err != nil {
		return err
	}
	b.plans["Corporate"] = corp
	return nil
}

func (b *scenarioBench) day(offset int) date.Date {
	return b.firstDate.AddDays(offset)
}
