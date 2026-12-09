package ledger

import (
	"context"

	"go.laravel.com/feature"

	"app/features"
	"app/models"
)

func facilitiesOn(ctx context.Context, prop *models.Property) (bool, error) {
	return feature.For(prop).Active(ctx, features.Facilities)
}
