package factories

import (
	"context"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions/access"
	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func ForProperty(property models.Property) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.PropertyID = new(property.ID)
	}
}

func Admin(_ *factory.Faker, user *models.User) {
	user.IsAdmin = true
	user.PropertyID = nil
}

func UnitOwnerUser(_ *factory.Faker, user *models.User) {
	user.IsUnitOwner = true
	user.IsAdmin = false
	user.PropertyID = nil
}

func Deactivated(fake *factory.Faker, user *models.User) {
	user.DeactivatedAt = new(fake.Now())
}

// OwnerOf makes a user who owns prop through a real owner membership, the way production grants access.
func OwnerOf(prop models.Property) *factory.Factory[models.User] {
	return User.State(ForProperty(prop)).AfterCreating(func(ctx context.Context, user *models.User) error {
		if err := access.SeedDefaultRoles(ctx, &prop); err != nil {
			return err
		}
		role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(ctx)
		if err != nil {
			return err
		}
		return model.Create(ctx, &models.PropertyMembership{PropertyID: prop.ID, UserID: user.ID, RoleID: role.ID})
	})
}
