package inventory

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/features"
	"app/models"
)

var (
	ErrUnitTypeNameTaken     = errors.New("an active unit type with this name already exists")
	ErrUnitTypeArchived      = errors.New("archived unit types are read-only; restore it first")
	ErrUnitTypeHasFutureStay = errors.New("cannot archive a unit type with upcoming or in-house stays")
	ErrSellUnitInvalid       = errors.New("choose a valid sell unit")
	ErrSellUnitImmutable     = errors.New("selling mode is fixed when a unit type is created")
	ErrTermsDocumentInvalid  = errors.New("choose a registration terms document belonging to this property")
)

type UnitTypeInput struct {
	Name            string
	SellUnit        models.SellUnit
	Description     *string
	MaxAdults       int
	MaxChildren     int
	BaseOccupancy   int
	SmokingAllowed  bool
	PetsAllowed     bool
	PrintLabel      *string
	TermsDocumentID *int64
}

func CreateUnitType(ctx context.Context, prop *models.Property, actor *models.User, input UnitTypeInput) (models.UnitType, error) {
	name := strings.TrimSpace(input.Name)
	sellUnit := input.SellUnit
	if sellUnit == "" {
		sellUnit = models.SellUnitUnit
	}
	if !sellUnit.Valid() {
		return models.UnitType{}, ErrSellUnitInvalid
	}
	if sellUnit == models.SellUnitBed {
		active, err := feature.For(prop).Active(ctx, features.BedRoomTypes)
		if err != nil {
			return models.UnitType{}, err
		}
		if !active {
			return models.UnitType{}, ErrBedFeatureInactive
		}
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitType, error) {
		if taken, err := unitTypeNameTaken(ctx, prop.ID, name, 0); err != nil || taken {
			if err != nil {
				return models.UnitType{}, err
			}
			return models.UnitType{}, ErrUnitTypeNameTaken
		}

		if err := validateUnitTypeTermsDoc(ctx, prop.ID, input.TermsDocumentID); err != nil {
			return models.UnitType{}, err
		}

		maxPos, err := db.SelectOne[int](ctx, "select coalesce(max(position), 0) from unit_types where property_id = ?", prop.ID)
		if err != nil {
			return models.UnitType{}, err
		}

		ut := models.UnitType{
			PropertyID:      prop.ID,
			Name:            name,
			SellUnit:        sellUnit,
			Description:     core.TrimOptional(input.Description),
			MaxAdults:       max(1, input.MaxAdults),
			MaxChildren:     max(0, input.MaxChildren),
			BaseOccupancy:   max(1, input.BaseOccupancy),
			SmokingAllowed:  input.SmokingAllowed,
			PetsAllowed:     input.PetsAllowed,
			PrintLabel:      normalizePrintLabel(input.PrintLabel),
			TermsDocumentID: input.TermsDocumentID,
			Position:        maxPos + 1,
		}
		if err := model.Create(ctx, &ut); err != nil {
			return models.UnitType{}, err
		}
		if err := core.LogActivity(ctx, new(prop.ID), actor, "unit_type.created", "unit_type", ut.ID, map[string]any{"name": ut.Name}); err != nil {
			return models.UnitType{}, err
		}

		return ut, nil
	})
}

func UpdateUnitType(ctx context.Context, prop *models.Property, actor *models.User, unitTypeID int64, input UnitTypeInput) (models.UnitType, error) {
	name := strings.TrimSpace(input.Name)
	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitType, error) {
		ut, err := model.Query[models.UnitType]().WhereEq("id", unitTypeID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.UnitType{}, err
		}
		if ut.IsArchived() {
			return models.UnitType{}, ErrUnitTypeArchived
		}
		if input.SellUnit != "" && input.SellUnit != ut.SellUnit {
			return models.UnitType{}, ErrSellUnitImmutable
		}
		if taken, err := unitTypeNameTaken(ctx, prop.ID, name, ut.ID); err != nil || taken {
			if err != nil {
				return models.UnitType{}, err
			}
			return models.UnitType{}, ErrUnitTypeNameTaken
		}

		if err := validateUnitTypeTermsDoc(ctx, prop.ID, input.TermsDocumentID); err != nil {
			return models.UnitType{}, err
		}

		ut.Name = name
		ut.Description = core.TrimOptional(input.Description)
		ut.MaxAdults = max(1, input.MaxAdults)
		ut.MaxChildren = max(0, input.MaxChildren)
		ut.BaseOccupancy = max(1, input.BaseOccupancy)
		ut.SmokingAllowed = input.SmokingAllowed
		ut.PetsAllowed = input.PetsAllowed
		ut.PrintLabel = normalizePrintLabel(input.PrintLabel)
		ut.TermsDocumentID = input.TermsDocumentID

		if err := model.Save(ctx, &ut); err != nil {
			return models.UnitType{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_type.updated", "unit_type", ut.ID, map[string]any{"name": ut.Name})
		return ut, err
	})
}

func ArchiveUnitType(ctx context.Context, prop *models.Property, actor *models.User, unitTypeID int64) (models.UnitType, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitType, error) {
		ut, err := model.Query[models.UnitType]().WhereEq("id", unitTypeID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.UnitType{}, err
		}
		if ut.IsArchived() {
			return ut, nil
		}

		hasFuture, err := db.SelectOne[bool](ctx, `
			select exists(
				select 1 from stays s
				where s.property_id = ? and s.unit_type_id = ?
				  and s.status in ('confirmed', 'checked_in')
				  and s.departure_date > ?
			)
		`, prop.ID, ut.ID, prop.BusinessDate)
		if err != nil {
			return models.UnitType{}, err
		}
		if hasFuture {
			return models.UnitType{}, ErrUnitTypeHasFutureStay
		}

		now := date.Now(ctx)
		ut.ArchivedAt = &now
		if err := model.Save(ctx, &ut); err != nil {
			return models.UnitType{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_type.archived", "unit_type", ut.ID, map[string]any{"name": ut.Name})
		return ut, err
	})
}

func RestoreUnitType(ctx context.Context, prop *models.Property, actor *models.User, unitTypeID int64) (models.UnitType, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitType, error) {
		ut, err := model.Query[models.UnitType]().WhereEq("id", unitTypeID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.UnitType{}, err
		}
		if !ut.IsArchived() {
			return ut, nil
		}
		if taken, err := unitTypeNameTaken(ctx, prop.ID, ut.Name, ut.ID); err != nil || taken {
			if err != nil {
				return models.UnitType{}, err
			}
			return models.UnitType{}, ErrUnitTypeNameTaken
		}

		ut.ArchivedAt = nil
		if err := model.Save(ctx, &ut); err != nil {
			return models.UnitType{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_type.restored", "unit_type", ut.ID, map[string]any{"name": ut.Name})
		return ut, err
	})
}

func unitTypeNameTaken(ctx context.Context, propertyID int64, name string, ignoreID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from unit_types
			where property_id = ? and archived_at is null
			  and lower(name) = lower(?) and id <> ?
		)
	`, propertyID, name, ignoreID)
}

func normalizePrintLabel(raw *string) *string {
	trimmed := core.TrimOptional(raw)
	if trimmed == nil {
		return nil
	}
	upper := strings.ToUpper(*trimmed)
	if len(upper) > 12 {
		upper = upper[:12]
	}
	return &upper
}

func validateUnitTypeTermsDoc(ctx context.Context, propertyID int64, docID *int64) error {
	if docID == nil {
		return nil
	}
	ok, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from terms_documents
			where id = ? and property_id = ? and kind = ?
		)
	`, *docID, propertyID, models.TermsKindRegistration)
	if err != nil {
		return err
	}
	if !ok {
		return ErrTermsDocumentInvalid
	}
	return nil
}
