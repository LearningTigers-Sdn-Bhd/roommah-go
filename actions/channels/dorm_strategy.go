package channels

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"

	"app/integrations/channex"
	"app/models"
)

var ErrNativeDormPending = errors.New("Native dorms on channels are pending verification.")

type ChannelCapabilityResult struct {
	Supported bool   `json:"supported"`
	Detail    string `json:"detail"`
}

type DormChannelSpec struct {
	Strategy         models.DormStrategy
	RoomKind         string
	OccAdults        int
	OccChildren      int
	DefaultOccupancy int
}

// ResolveDormStrategy resolves the active dorm strategy for a unit type.
// NativeDorm stays off until staging verification passes, whatever platform/property settings specify.
func ResolveDormStrategy(_ context.Context, _ int64, _ int64) models.DormStrategy {
	return models.DormStrategyBedAsUnit
}

// ValidateDormStrategy refuses NativeDorm until staging checks are verified.
func ValidateDormStrategy(strategy models.DormStrategy) error {
	if strategy == models.DormStrategyNativeDorm {
		return ErrNativeDormPending
	}
	if !strategy.Valid() {
		return errors.New("choose a valid dorm strategy")
	}
	return nil
}

func DormSpecForUnitType(ctx context.Context, ut models.UnitType) DormChannelSpec {
	if ut.IsBedType() {
		strategy := ResolveDormStrategy(ctx, ut.PropertyID, ut.ID)
		return DormChannelSpec{
			Strategy:         strategy,
			RoomKind:         "room",
			OccAdults:        1,
			OccChildren:      0,
			DefaultOccupancy: 1,
		}
	}
	maxAdults := max(1, ut.MaxAdults)
	return DormChannelSpec{
		Strategy:         models.DormStrategyBedAsUnit,
		RoomKind:         "room",
		OccAdults:        maxAdults,
		OccChildren:      max(0, ut.MaxChildren),
		DefaultOccupancy: min(max(1, ut.BaseOccupancy), maxAdults),
	}
}

func CheckChannelPairCapability(ctx context.Context, ut models.UnitType, plan models.RatePlan) (ChannelCapabilityResult, error) {
	if ut.IsBedType() {
		if plan.PricingBasis != models.PricingPerBed {
			return ChannelCapabilityResult{Supported: false, Detail: "On channels a dorm sells its per-bed plans only."}, nil
		}
		activeBeds, err := countActiveBedsForUnitType(ctx, ut.PropertyID, ut.ID)
		if err != nil {
			return ChannelCapabilityResult{}, err
		}
		if activeBeds == 0 {
			return ChannelCapabilityResult{Supported: false, Detail: "This dorm has no active beds."}, nil
		}
		return ChannelCapabilityResult{Supported: true}, nil
	}
	if plan.PricingBasis == models.PricingPerBed {
		return ChannelCapabilityResult{Supported: false, Detail: "A per-bed plan goes on channels with a dorm room type only."}, nil
	}
	return ChannelCapabilityResult{Supported: true}, nil
}

func ChannelRoomTypePayload(ctx context.Context, extPropID string, ut models.UnitType, count int) channex.RoomTypeInput {
	spec := DormSpecForUnitType(ctx, ut)
	return channex.RoomTypeInput{
		PropertyID:       extPropID,
		Title:            ut.Name,
		CountOfRooms:     max(1, count),
		OccAdults:        spec.OccAdults,
		OccChildren:      spec.OccChildren,
		OccInfants:       0,
		DefaultOccupancy: spec.DefaultOccupancy,
		RoomKind:         spec.RoomKind,
	}
}

func ChannelRatePlanPayload(ctx context.Context, extPropID, extRT, currency string, ut models.UnitType, plan models.RatePlan) (channex.RatePlanInput, models.ChannelSellMode) {
	sellMode := determineSellMode(plan, ut)
	spec := DormSpecForUnitType(ctx, ut)
	options := buildRatePlanOptions(sellMode, spec.OccAdults)
	return channex.RatePlanInput{
		PropertyID:  extPropID,
		RoomTypeID:  extRT,
		Title:       fmt.Sprintf("%s · %s", plan.Name, ut.Name),
		Currency:    currency,
		SellMode:    string(sellMode),
		RateMode:    "manual",
		ChildrenFee: plan.ExtraChildAmount.Round(2).String(),
		InfantFee:   "0.00",
		Options:     options,
	}, sellMode
}

func countActiveBedsForUnitType(ctx context.Context, propertyID, unitTypeID int64) (int, error) {
	return db.SelectOne[int](ctx, `
		select count(*)::int
		from beds b
		join units u on u.id = b.unit_id
		where u.property_id = ? and u.unit_type_id = ?
			and u.status = 'available' and u.archived_at is null and b.archived_at is null
	`, propertyID, unitTypeID)
}
