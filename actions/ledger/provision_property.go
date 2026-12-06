package ledger

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

type CreatePropertyInput struct {
	Name         string
	PropertyType *models.PropertyType
	CountryCode  string
	Currency     string
	Prefix       string
	PartnerID    *int64
}

func CreateProperty(ctx context.Context, actor *models.User, input CreatePropertyInput) (models.Property, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Property, error) {
		code, err := core.IssuePropertyCode(ctx, input.Prefix)
		if err != nil {
			return models.Property{}, err
		}

		country := strings.ToUpper(strings.TrimSpace(input.CountryCode))
		if country == "" {
			country = "MY"
		}
		currency := strings.ToUpper(strings.TrimSpace(input.Currency))
		if currency == "" {
			currency = "MYR"
		}

		prop := models.Property{
			Code:                code,
			Name:                strings.TrimSpace(input.Name),
			PartnerID:           input.PartnerID,
			PropertyType:        input.PropertyType,
			Status:              models.PropertyOnboarding,
			CountryCode:         country,
			Currency:            currency,
			BusinessDate:        date.Today(ctx),
			OnboardingStartedAt: new(date.Now(ctx)),
		}
		if err := model.Create(ctx, &prop); err != nil {
			return models.Property{}, err
		}

		if err := SeedPropertyDefaults(ctx, &prop); err != nil {
			return models.Property{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "property.created", "property", prop.ID, map[string]any{
			"code": prop.Code,
			"name": prop.Name,
		})
		return prop, err
	})
}
