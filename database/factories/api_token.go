package factories

import (
	"crypto/sha256"
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var APIToken = factory.New(func(fake *factory.Faker) models.APIToken {
	return models.APIToken{
		Name:        fake.Company(),
		Ability:     models.APIAbilityAIChat,
		TokenDigest: fmt.Sprintf("%x", sha256.Sum256([]byte(fake.UUID()))),
	}
})
