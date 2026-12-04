package factories

import (
	"go.laravel.com/factory"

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

func Deactivated(fake *factory.Faker, user *models.User) {
	user.DeactivatedAt = new(fake.Now())
}
