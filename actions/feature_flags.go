package actions

import (
	"context"
	"errors"

	"go.laravel.com/feature"

	"app/features"
	"app/models"
)

var ErrFeatureNotFound = errors.New("feature flag does not exist")

func SetPropertyFeature(ctx context.Context, actor *models.User, prop *models.Property, featureName string, active bool) (bool, error) {
	info, ok := features.Lookup(featureName)
	if !ok {
		return false, ErrFeatureNotFound
	}

	current, err := feature.For(prop).Active(ctx, info.Flag)
	if err != nil {
		return false, err
	}
	if current == active {
		return false, nil
	}

	if active {
		if err := feature.For(prop).Activate(ctx, info.Flag); err != nil {
			return false, err
		}
	} else {
		if err := feature.For(prop).Deactivate(ctx, info.Flag); err != nil {
			return false, err
		}
	}

	event := "feature.deactivated"
	if active {
		event = "feature.activated"
	}

	return true, LogActivity(ctx, new(prop.ID), actor, event, "property", prop.ID, map[string]any{"feature": info.Name})
}
