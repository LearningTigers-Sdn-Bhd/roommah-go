package ledger

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/models"
)

var facilityCodeChars = regexp.MustCompile(`[^A-Z0-9]+`)

// FacilityInput is the Add and Details form. DefaultAmount nil is Charge by hand. TaxIDs nil keeps the taxes.
type FacilityInput struct {
	Kind          models.FacilityKind
	Name          string
	Code          string
	BookedBy      models.FacilityBookedBy
	Capacity      int
	RateBasis     models.FacilityRateBasis
	DefaultAmount *numeric.Decimal
	PrivateAmount *numeric.Decimal
	NeedsGuide    bool
	NeedsBoat     bool
	Active        bool
	TaxIDs        []int64
}

var (
	ErrFacilityNameTaken      = facilityRefusal("facility_name_taken", "Another activity or facility already uses this name.")
	ErrChargeItemNameTaken    = facilityRefusal("charge_item_name_taken", "A charge item already uses this name. Choose another name.")
	ErrFacilityBookedByLocked = facilityRefusal("booked_by_locked", "Cancel or move its future bookings first.")
	ErrFacilityHasLive        = facilityRefusal("has_live_bookings", "Cancel or move its bookings first.")
	ErrFacilityInvalid        = facilityRefusal("facility_invalid", "Enter a name, Booked by, How many (1 to 9999) and a rate basis.")
	ErrFacilityAmountNegative = facilityRefusal("amount_negative", "Enter an amount of 0.00 or more.")
)

// FacilityCodeFromName derives a charge code: Riverside Hall becomes RIVERSIDE_HALL.
func FacilityCodeFromName(name string) string {
	code := strings.Trim(facilityCodeChars.ReplaceAllString(strings.ToUpper(strings.TrimSpace(name)), "_"), "_")
	if len(code) > 32 {
		code = strings.TrimRight(code[:32], "_")
	}
	return code
}

func (in *FacilityInput) normalize() error {
	in.Name = strings.TrimSpace(in.Name)
	if !in.Kind.Valid() {
		in.Kind = models.FacilityKindForBookedBy(in.BookedBy)
	}
	if in.Name == "" || !in.BookedBy.Valid() || !in.RateBasis.Valid() || in.Capacity < 1 || in.Capacity > 9999 {
		return ErrFacilityInvalid
	}
	if (in.DefaultAmount != nil && in.DefaultAmount.Sign() < 0) || (in.PrivateAmount != nil && in.PrivateAmount.Sign() < 0) {
		return ErrFacilityAmountNegative
	}
	if in.BookedBy == models.FacilityByItem {
		in.PrivateAmount = nil
	}
	if in.Kind == models.FacilityKindFacility {
		in.NeedsGuide, in.NeedsBoat = false, false
	}
	if strings.TrimSpace(in.Code) == "" {
		in.Code = FacilityCodeFromName(in.Name)
	}
	return nil
}

func (in FacilityInput) chargeItem() access.ChargeItemInput {
	return access.ChargeItemInput{
		Name: in.Name, Code: in.Code, Category: models.CatFacility, DefaultAmount: in.DefaultAmount,
		ChargingUnit: models.ChargingPerItem, AllowOverride: true, Active: in.Active,
	}
}

// CreateFacility creates the facility and its own charge item in one transaction. It goes last in its kind's list.
func CreateFacility(ctx context.Context, prop *models.Property, actor *models.User, input FacilityInput) (models.Facility, error) {
	if err := input.normalize(); err != nil {
		return models.Facility{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Facility, error) {
		if err := requireFacilityNameFree(ctx, prop.ID, input.Name, 0, 0); err != nil {
			return models.Facility{}, err
		}
		item, err := access.CreateChargeItem(ctx, prop, actor, input.chargeItem())
		if err != nil {
			return models.Facility{}, err
		}
		if !input.Active {
			if _, err := access.UpdateChargeItem(ctx, prop, actor, item.ID, input.chargeItem()); err != nil {
				return models.Facility{}, err
			}
		}
		position, err := db.SelectOne[int](ctx, "select coalesce(max(position), 0) + 1 from facilities where property_id = ?", prop.ID)
		if err != nil {
			return models.Facility{}, err
		}
		f := models.Facility{
			PropertyID: prop.ID, Kind: input.Kind, Name: input.Name, BookedBy: input.BookedBy, Capacity: input.Capacity,
			ChargeItemID: item.ID, RateBasis: input.RateBasis, PrivateAmount: input.PrivateAmount,
			NeedsGuide: input.NeedsGuide, NeedsBoat: input.NeedsBoat, Position: position, Active: input.Active,
		}
		if err := model.Create(ctx, &f); err != nil {
			return f, err
		}
		if input.TaxIDs != nil {
			if err := access.SetChargeItemTaxes(ctx, prop, actor, item.ID, input.TaxIDs); err != nil {
				return f, err
			}
		}
		return f, core.LogActivity(ctx, new(prop.ID), actor, "facility.created", "facility", f.ID, map[string]any{"name": f.Name, "kind": string(f.Kind)})
	})
}

// UpdateFacility updates the facility and its charge item. Booked by cannot change while a future booking is live.
func UpdateFacility(ctx context.Context, prop *models.Property, actor *models.User, facilityID int64, input FacilityInput) (models.Facility, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Facility, error) {
		f, err := lockFacility(ctx, prop.ID, facilityID)
		if err != nil {
			return f, err
		}
		if f.ArchivedAt != nil {
			return f, errFacilityNotFound
		}
		input.Kind = f.Kind
		if f.Kind == models.FacilityKindFacility {
			input.NeedsGuide, input.NeedsBoat = f.NeedsGuide, f.NeedsBoat
		}
		if err := input.normalize(); err != nil {
			return f, err
		}
		if f.Kind == models.FacilityKindFacility {
			input.NeedsGuide, input.NeedsBoat = f.NeedsGuide, f.NeedsBoat
		}
		if err := requireFacilityNameFree(ctx, prop.ID, input.Name, f.ID, f.ChargeItemID); err != nil {
			return f, err
		}
		if input.BookedBy != f.BookedBy {
			if live, err := facilityHasUpcomingBookings(ctx, prop, f.ID); err != nil || live {
				return f, firstErr(err, ErrFacilityBookedByLocked)
			}
		}
		if _, err := access.UpdateChargeItem(ctx, prop, actor, f.ChargeItemID, input.chargeItem()); err != nil {
			return f, err
		}
		if input.TaxIDs != nil {
			if err := access.SetChargeItemTaxes(ctx, prop, actor, f.ChargeItemID, input.TaxIDs); err != nil {
				return f, err
			}
		}
		f.Name, f.BookedBy, f.Capacity, f.RateBasis, f.PrivateAmount = input.Name, input.BookedBy, input.Capacity, input.RateBasis, input.PrivateAmount
		f.NeedsGuide, f.NeedsBoat, f.Active = input.NeedsGuide, input.NeedsBoat, input.Active
		if err := model.Save(ctx, &f); err != nil {
			return f, err
		}
		return f, core.LogActivity(ctx, new(prop.ID), actor, "facility.updated", "facility", f.ID, map[string]any{"name": f.Name, "active": f.Active})
	})
}

func requireFacilityNameFree(ctx context.Context, propertyID int64, name string, exceptFacilityID, exceptItemID int64) error {
	taken, err := db.SelectOne[bool](ctx, "select exists(select 1 from facilities where property_id = ? and lower(name) = lower(?) and id <> ?)", propertyID, name, exceptFacilityID)
	if err != nil || taken {
		return firstErr(err, ErrFacilityNameTaken)
	}
	itemTaken, err := db.SelectOne[bool](ctx, "select exists(select 1 from charge_items where property_id = ? and lower(name) = lower(?) and id <> ?)", propertyID, name, exceptItemID)
	if err != nil || itemTaken {
		return firstErr(err, ErrChargeItemNameTaken)
	}
	return nil
}

// facilityHasUpcomingBookings is true while a Tentative or Confirmed booking is dated on or after the business date.
func facilityHasUpcomingBookings(ctx context.Context, prop *models.Property, facilityID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists(select 1 from facility_bookings where property_id = ? and facility_id = ?
		and status <> 'cancelled' and booking_date >= ?)`, prop.ID, facilityID, prop.BusinessDate)
}
