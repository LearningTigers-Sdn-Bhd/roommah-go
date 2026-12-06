package seeders

import (
	"context"
	"errors"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/access"
	"app/actions/core"
	"app/actions/onboarding"
	"app/models"
)

type demoProperty struct {
	property  models.Property
	owner     models.User
	inventory []demoUnit
}

func DemoSeeder(password string) laravel.Seeder {
	return laravel.Seeder{Name: "demo", Run: func(ctx context.Context) error {
		if len(strings.TrimSpace(password)) < 8 {
			return errors.New("set DEMO_PASSWORD to at least eight characters")
		}
		return db.Transaction(ctx, func(ctx context.Context) error { return seedDemo(ctx, password) })
	}}
}

func seedDemo(ctx context.Context, password string) error {
	any, err := model.Query[models.Property]().Exists(ctx)
	if err != nil {
		return err
	}
	if any {
		return errors.New("the demo seeder requires an empty database")
	}
	today := date.Today(ctx)
	first := core.MonthStart(today).AddDays(-1)
	main, err := provisionDemoProperty(ctx, password, "Rainforest Quay Suites", "Kuching", "host@demo.roommah.test", models.PropertyServicedApartment, first,
		[]demoUnitType{{"Riverfront Studio", "A", 4, "185.00", 2}, {"Family Suite", "B", 3, "320.00", 4}, {"Courtyard Loft", "C", 3, "240.00", 3}})
	if err != nil {
		return err
	}
	other, err := provisionDemoProperty(ctx, password, "Santubong Garden Homes", "Santubong", "garden@demo.roommah.test", models.PropertyHomestay, today,
		[]demoUnitType{{"Garden House", "G", 3, "220.00", 4}})
	if err != nil {
		return err
	}
	if err := seedDemoGroup(ctx, &main, &other); err != nil {
		return err
	}
	if err := seedDemoHistory(ctx, &main, today); err != nil {
		return err
	}
	return seedDemoBookings(ctx, &other)
}

func provisionDemoProperty(ctx context.Context, password, name, city, email string, kind models.PropertyType, opening date.Date, types []demoUnitType) (demoProperty, error) {
	prop, err := onboarding.CreateProperty(ctx, nil, onboarding.CreatePropertyInput{Name: name, PropertyType: &kind, Prefix: "RM"})
	if err != nil {
		return demoProperty{}, err
	}
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(ctx)
	if err != nil {
		return demoProperty{}, err
	}
	invite, err := access.InviteStaff(ctx, &prop, nil, true, email, role.ID)
	if err != nil {
		return demoProperty{}, err
	}
	owner, err := access.AcceptStaffInvitation(ctx, invite.PlainToken, "Demo Host", password)
	if err != nil {
		return demoProperty{}, err
	}
	err = onboarding.UpdatePropertyAndSettings(ctx, &owner, &prop, onboarding.UpdatePropertyInput{
		Name: name, City: &city, TimeZone: new("Asia/Kuching"), CheckInTime: "15:00", CheckOutTime: "11:00",
		WeekendNights: models.WeekendNights("fri_sat"), DefaultLocale: models.Locale("en"),
	})
	if err != nil {
		return demoProperty{}, err
	}
	prop, err = onboarding.OpenProvisionedProperty(ctx, prop.ID, opening)
	if err != nil {
		return demoProperty{}, err
	}
	p := demoProperty{property: prop, owner: owner}
	for _, kind := range types {
		if err := seedDemoInventory(ctx, &p, kind); err != nil {
			return demoProperty{}, err
		}
	}
	return p, nil
}

func seedDemoGroup(ctx context.Context, a, b *demoProperty) error {
	group, err := access.CreatePropertyGroup(ctx, &a.owner, "Sarawak Short Stays")
	if err != nil {
		return err
	}
	for _, demo := range []*demoProperty{a, b} {
		if err := access.AddPropertyToGroup(ctx, &a.owner, &demo.property, group.ID); err != nil {
			return err
		}
		demo.property.PropertyGroupID = &group.ID
	}
	role, err := model.Query[models.Role]().WhereEq("property_id", b.property.ID).WhereEq("default_role", models.RoleManager).First(ctx)
	if err != nil {
		return err
	}
	_, err = access.GrantPropertyAccess(ctx, &b.property, &b.owner, true, a.owner.ID, role.ID)
	return err
}
