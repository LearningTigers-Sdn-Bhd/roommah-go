package ledger

import (
	"context"

	"app/actions/access"
	"app/actions/core"
	"app/models"
)

func SeedPropertyDefaults(ctx context.Context, prop *models.Property) error {
	if err := core.SeedPropertySettings(ctx, prop); err != nil {
		return err
	}
	if err := core.SeedPropertyAgeGroups(ctx, prop.ID); err != nil {
		return err
	}
	if err := core.SeedMealPeriods(ctx, prop.ID); err != nil {
		return err
	}
	if err := core.SeedPropertyPrintSettings(ctx, prop.ID); err != nil {
		return err
	}
	if err := access.SeedDefaultRoles(ctx, prop); err != nil {
		return err
	}
	if err := SeedBookingSources(ctx, prop); err != nil {
		return err
	}
	if err := SeedDefaultRegistrationTerms(ctx, prop); err != nil {
		return err
	}

	return access.SeedCatalogues(ctx, prop)
}
