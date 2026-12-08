package channels

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/integrations/channex"
	"app/models"
	"app/services"
)

var (
	ErrChannelNotSynced       = errors.New("sync the property structure to Channex first")
	ErrChannelOTAInvalid      = errors.New("unsupported OTA channel")
	ErrChannelMappingRequired = errors.New("map at least one room and rate plan before activating this channel")
	ErrChannelNoMappedPlans   = errors.New("add at least one active unit type and rate plan before syncing to Channex")
	ErrChannelSuspended       = errors.New("reactivate the property before sending updates to Channex")
)

func requireChannelPush(ctx context.Context, propertyID int64) error {
	status, err := db.SelectOne[models.PropertyStatus](ctx, "select status from properties where id=?", propertyID)
	if err == nil && status == models.PropertySuspended {
		return ErrChannelSuspended
	}
	return err
}

func GetOrCreateChannelProperty(ctx context.Context, prop *models.Property) (models.ChannelProperty, error) {
	cp, err := model.Query[models.ChannelProperty]().WhereEq("property_id", prop.ID).First(ctx)
	if err == nil {
		return cp, nil
	}
	if !db.IsNotFound(err) {
		return models.ChannelProperty{}, err
	}
	cp = models.ChannelProperty{
		PropertyID: prop.ID,
		Provider:   "channex",
		Status:     models.ChannelPropertyNotSynced,
	}
	if err := model.Create(ctx, &cp); err != nil {
		return models.ChannelProperty{}, err
	}
	return cp, nil
}

func SyncChannelStructure(ctx context.Context, prop *models.Property, actor *models.User) (models.ChannelProperty, error) {
	if err := requireChannelPush(ctx, prop.ID); err != nil {
		return models.ChannelProperty{}, err
	}
	svc := services.From(ctx)
	if !svc.ChannexConfigured() {
		return models.ChannelProperty{}, channex.ErrNotConfigured
	}
	cp, err := GetOrCreateChannelProperty(ctx, prop)
	if err != nil {
		return models.ChannelProperty{}, err
	}
	firstSync := cp.StructureSyncedAt == nil

	unitTypes, plans, err := loadSyncableStructure(ctx, prop.ID)
	if err != nil {
		return models.ChannelProperty{}, err
	}
	if len(unitTypes) == 0 || len(plans) == 0 {
		return models.ChannelProperty{}, ErrChannelNoMappedPlans
	}

	extPropID, err := syncChannexPropertyRecord(ctx, prop, &cp, svc)
	if err != nil {
		return markChannelPropertyError(ctx, cp, err)
	}
	utExtIDs, err := syncChannexUnitTypes(ctx, prop.ID, cp.ID, extPropID, unitTypes, svc.Channex)
	if err != nil {
		return markChannelPropertyError(ctx, cp, err)
	}
	if err := syncChannexRatePlans(ctx, prop, cp.ID, extPropID, unitTypes, plans, utExtIDs, svc.Channex); err != nil {
		return markChannelPropertyError(ctx, cp, err)
	}

	now := date.Now(ctx)
	cp.ExternalPropertyID = &extPropID
	cp.Status = models.ChannelPropertySynced
	cp.StructureSyncedAt = &now
	cp.LastError = nil
	if err := model.Save(ctx, &cp); err != nil {
		return models.ChannelProperty{}, err
	}
	_ = core.LogActivity(ctx, new(prop.ID), actor, "channel.structure_synced", "channel_property", cp.ID, map[string]any{
		"unit_types": len(unitTypes), "rate_plans": len(plans),
	})
	if firstSync {
		_, _ = QueueChannelFullSync(ctx, prop, actor, true)
	}
	return cp, nil
}

func loadSyncableStructure(ctx context.Context, propertyID int64) ([]models.UnitType, []models.RatePlan, error) {
	unitTypes, err := model.Query[models.UnitType]().
		WhereEq("property_id", propertyID).WhereNull("archived_at").OrderBy("position").Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	plans, err := model.Query[models.RatePlan]().
		WhereEq("property_id", propertyID).WhereEq("active", true).WhereNull("archived_at").
		WhereNe("pricing_basis", models.PricingDayUse).OrderBy("position").Get(ctx)
	return unitTypes, plans, err
}

func syncChannexPropertyRecord(ctx context.Context, prop *models.Property, cp *models.ChannelProperty, svc *services.Services) (string, error) {
	tz := "Asia/Kuala_Lumpur"
	if setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(ctx); err == nil && setting.TimeZone != "" {
		tz = setting.TimeZone
	}
	pType := "vacation_rental"
	if prop.PropertyType != nil && *prop.PropertyType == models.PropertyServicedApartment {
		pType = "apart_hotel"
	}
	input := channex.PropertyInput{
		Title: prop.Name, Currency: prop.Currency, TimeZone: tz, PropertyType: pType,
		Country: prop.CountryCode, City: core.DerefString(prop.City), Address: core.DerefString(prop.AddressLine1),
		ZipCode: core.DerefString(prop.PostalCode), Email: core.DerefString(prop.ContactEmail),
		Phone: core.DerefString(prop.ContactPhone), GroupID: svc.ChannexGroupID,
	}
	if cp.ExternalPropertyID != nil && *cp.ExternalPropertyID != "" {
		return *cp.ExternalPropertyID, svc.Channex.UpdateProperty(ctx, *cp.ExternalPropertyID, input)
	}
	return svc.Channex.CreateProperty(ctx, input)
}

func syncChannexUnitTypes(ctx context.Context, propID, cpID int64, extPropID string, types []models.UnitType, gw channex.Gateway) (map[int64]string, error) {
	counts, err := inventory.CountActiveUnitsByType(ctx, propID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(types))
	for _, ut := range types {
		count := max(1, counts[ut.ID])
		in := channex.RoomTypeInput{
			PropertyID: extPropID, Title: ut.Name, CountOfRooms: count,
			OccAdults: max(1, ut.MaxAdults), OccChildren: max(0, ut.MaxChildren),
			OccInfants: 0, DefaultOccupancy: min(max(1, ut.BaseOccupancy), max(1, ut.MaxAdults)),
			RoomKind: "room",
		}
		existing, findErr := model.Query[models.ChannelUnitTypeMapping]().
			WhereEq("channel_property_id", cpID).WhereEq("unit_type_id", ut.ID).First(ctx)
		if findErr == nil {
			if err := gw.UpdateRoomType(ctx, existing.ExternalRoomTypeID, in); err != nil {
				return nil, err
			}
			out[ut.ID] = existing.ExternalRoomTypeID
			continue
		}
		extID, err := gw.CreateRoomType(ctx, in)
		if err != nil {
			return nil, err
		}
		mapping := models.ChannelUnitTypeMapping{
			PropertyID: propID, ChannelPropertyID: cpID, UnitTypeID: ut.ID, ExternalRoomTypeID: extID,
		}
		if err := model.Create(ctx, &mapping); err != nil {
			return nil, err
		}
		out[ut.ID] = extID
	}
	return out, nil
}

func syncChannexRatePlans(
	ctx context.Context,
	prop *models.Property,
	cpID int64,
	extPropID string,
	types []models.UnitType,
	plans []models.RatePlan,
	utExtIDs map[int64]string,
	gw channex.Gateway,
) error {
	for _, ut := range types {
		extRT, ok := utExtIDs[ut.ID]
		if !ok {
			continue
		}
		for _, plan := range plans {
			linked, err := inventory.IsPlanLinkedToUnitType(ctx, plan.ID, ut.ID)
			if err != nil || !linked {
				continue
			}
			if err := syncSingleChannexRatePlan(ctx, prop, cpID, extPropID, extRT, ut, plan, gw); err != nil {
				return err
			}
		}
	}
	return nil
}

func syncSingleChannexRatePlan(
	ctx context.Context,
	prop *models.Property,
	cpID int64,
	extPropID, extRT string,
	ut models.UnitType,
	plan models.RatePlan,
	gw channex.Gateway,
) error {
	sellMode := determineSellMode(plan, ut)
	options := buildRatePlanOptions(sellMode, max(1, ut.MaxAdults))
	in := channex.RatePlanInput{
		PropertyID: extPropID, RoomTypeID: extRT,
		Title: fmt.Sprintf("%s · %s", plan.Name, ut.Name), Currency: prop.Currency,
		SellMode: string(sellMode), RateMode: "manual",
		ChildrenFee: plan.ExtraChildAmount.Round(2).String(), InfantFee: "0.00", Options: options,
	}
	existing, err := model.Query[models.ChannelRatePlanMapping]().
		WhereEq("channel_property_id", cpID).WhereEq("rate_plan_id", plan.ID).WhereEq("unit_type_id", ut.ID).First(ctx)
	if err == nil {
		if err := gw.UpdateRatePlan(ctx, existing.ExternalRatePlanID, in); err != nil {
			return err
		}
		existing.SellMode = sellMode
		return model.Save(ctx, &existing)
	}
	extID, err := gw.CreateRatePlan(ctx, in)
	if err != nil {
		return err
	}
	row := models.ChannelRatePlanMapping{
		PropertyID: prop.ID, ChannelPropertyID: cpID, RatePlanID: plan.ID,
		UnitTypeID: ut.ID, ExternalRatePlanID: extID, SellMode: sellMode,
	}
	return model.Create(ctx, &row)
}

func determineSellMode(plan models.RatePlan, ut models.UnitType) models.ChannelSellMode {
	if plan.PricingBasis == models.PricingPerGuest {
		return models.SellModePerPerson
	}
	if ut.MaxAdults > ut.BaseOccupancy && plan.ExtraAdultAmount.Sign() > 0 {
		return models.SellModePerPerson
	}
	return models.SellModePerRoom
}

func buildRatePlanOptions(mode models.ChannelSellMode, maxAdults int) []channex.RatePlanOption {
	if mode == models.SellModePerRoom {
		return []channex.RatePlanOption{{Occupancy: maxAdults, IsPrimary: true, Rate: "0.00"}}
	}
	opts := make([]channex.RatePlanOption, 0, maxAdults)
	for occ := 1; occ <= maxAdults; occ++ {
		opts = append(opts, channex.RatePlanOption{
			Occupancy: occ, IsPrimary: occ == maxAdults, Rate: "0.00",
		})
	}
	return opts
}

func markChannelPropertyError(ctx context.Context, cp models.ChannelProperty, syncErr error) (models.ChannelProperty, error) {
	msg := syncErr.Error()
	cp.Status = models.ChannelPropertyError
	cp.LastError = &msg
	_ = model.Save(ctx, &cp)
	return cp, syncErr
}
