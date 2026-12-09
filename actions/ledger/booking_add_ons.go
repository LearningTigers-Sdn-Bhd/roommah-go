package ledger

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func saveStaffBookingAddOns(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, input CreateStayInput) error {
	if len(input.AddOns) > 50 {
		return ErrTooManyAddOns
	}
	auto, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("active", true).WhereEq("auto_add", true).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, item := range auto {
		if stay.IsDayUse() && (item.ChargingUnit == models.ChargingPerNight || item.ChargingUnit == models.ChargingPerGuestNight) {
			continue
		}
		if slices.Contains(input.DeclinedAutoAddOns, item.ID) {
			if err := core.LogActivity(ctx, &prop.ID, actor, "reservation.auto_add_on_declined", "stay", stay.ID, map[string]any{"charge_item_id": item.ID}); err != nil {
				return err
			}
		} else if !slices.ContainsFunc(input.AddOns, func(row StayAddOnInput) bool { return row.ChargeItemID == item.ID }) {
			if err := addStayAddOnLocked(ctx, prop, actor, stay, StayAddOnInput{ChargeItemID: item.ID}, nil); err != nil {
				return fmt.Errorf("Automatic add-on %s: %w", item.Name, err)
			}
		}
	}
	for _, row := range input.AddOns {
		if err := addStayAddOnLocked(ctx, prop, actor, stay, row, nil); err != nil {
			return err
		}
	}
	return nil
}

func ApplyChannelAutoAddOns(ctx context.Context, prop *models.Property, stay models.Stay) error {
	auto, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("active", true).
		WhereEq("auto_add_channels", true).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, item := range auto {
		_ = AddStayAddOn(ctx, prop, nil, stay.ID, StayAddOnInput{ChargeItemID: item.ID})
	}
	return nil
}
