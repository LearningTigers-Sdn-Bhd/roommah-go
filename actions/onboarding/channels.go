package onboarding

import (
	"context"
	"errors"

	"go.laravel.com/db"

	"app/models"
)

var ErrOnboardingChannelChoice = errors.New("Choose at least one supported channel, or select Set up later.")

func PlannedOnboardingChannels(ctx context.Context, propertyID int64) ([]models.EnumOption, error) {
	codes, err := db.Select[string](ctx, `
		select channel_code from property_onboarding_channels where property_id = ? and selected
	`, propertyID)
	if err != nil {
		return nil, err
	}

	planned := make([]models.EnumOption, 0, len(codes))
	for _, code := range codes {
		if channel, ok := models.LookupChannelOTA(code); ok {
			planned = append(planned, models.EnumOption{Value: channel.Code, Label: channel.Name})
		}
	}
	return planned, nil
}

func saveOnboardingChannels(ctx context.Context, propertyID int64, skipped bool, codes []string) error {
	if skipped {
		codes = nil
	} else if len(codes) == 0 || len(codes) > len(models.SupportedChannelOTAs()) {
		return ErrOnboardingChannelChoice
	}
	for _, code := range codes {
		if _, ok := models.LookupChannelOTA(code); !ok {
			return ErrOnboardingChannelChoice
		}
	}

	if _, err := db.Exec(ctx, "update property_onboarding_channels set selected = false where property_id = ? and selected", propertyID); err != nil {
		return err
	}
	for _, code := range codes {
		if _, err := db.Exec(ctx, `
			insert into property_onboarding_channels (property_id, channel_code, selected) values (?, ?, true)
			on conflict (property_id, channel_code) do update set selected = true
		`, propertyID, code); err != nil {
			return err
		}
	}
	return nil
}
