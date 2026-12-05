package actions

import (
	"context"

	"app/actions/access"
	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

func SeedPropertyDefaults(ctx context.Context, prop *models.Property) error {
	if err := core.SeedPropertySettings(ctx, prop); err != nil {
		return err
	}
	if err := access.SeedDefaultRoles(ctx, prop); err != nil {
		return err
	}
	if err := ledger.SeedBookingSources(ctx, prop); err != nil {
		return err
	}
	if err := ledger.SeedDefaultRegistrationTerms(ctx, prop); err != nil {
		return err
	}

	return access.SeedCatalogues(ctx, prop)
}
