package actions

import (
	"context"

	"app/actions/core"
	"app/models"
)

func SeedPropertyDefaults(ctx context.Context, prop *models.Property) error {
	if err := core.SeedPropertySettings(ctx, prop); err != nil {
		return err
	}
	if err := SeedDefaultRoles(ctx, prop); err != nil {
		return err
	}
	if err := SeedBookingSources(ctx, prop); err != nil {
		return err
	}
	if err := SeedDefaultRegistrationTerms(ctx, prop); err != nil {
		return err
	}

	return SeedCatalogues(ctx, prop)
}
