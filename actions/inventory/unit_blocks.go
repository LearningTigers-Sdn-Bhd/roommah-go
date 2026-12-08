package inventory

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions/core"
	"app/events"
	"app/models"
)

var (
	ErrBlockPastStart        = errors.New("block start night cannot be before the current business date")
	ErrBlockInvalidRange     = errors.New("block end night must be on or after start night and under 365 nights")
	ErrBlockReasonInvalid    = errors.New("invalid block reason")
	ErrBlockNotesRequired    = errors.New("notes are required when reason is Other")
	ErrBlockUnitArchived     = errors.New("cannot block an archived unit")
	ErrBlockOverlap          = errors.New("this unit already has an overlapping open block")
	ErrBlockHasStay          = errors.New("this unit has a stay assigned during these nights; move the stay first")
	ErrBlockNotEditable      = errors.New("past or completed blocks cannot be edited")
	ErrBlockStartLocked      = errors.New("first night of an in-progress block cannot be changed")
	ErrBlockCannotEnd        = errors.New("only an open in-progress block can be ended early")
	ErrBlockCannotCancel     = errors.New("only an upcoming block can be cancelled")
	ErrBlockEndStatusInvalid = errors.New("ending a block requires Clean or Dirty housekeeping status")
)

type UnitBlockInput struct {
	UnitID   int64
	BedID    *int64
	Reason   models.UnitBlockReason
	StartsOn date.Date
	EndsOn   date.Date
	Notes    *string
}

func CreateUnitBlock(ctx context.Context, prop *models.Property, actor *models.User, input UnitBlockInput) (models.UnitBlock, error) {
	if err := validateBlockFields(prop, input.Reason, input.StartsOn, input.EndsOn, input.Notes, true); err != nil {
		return models.UnitBlock{}, err
	}

	var unitTypeID int64
	block, err := db.TransactionValue(ctx, func(ctx context.Context) (models.UnitBlock, error) {
		unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", input.UnitID, prop.ID)
		if err != nil {
			return models.UnitBlock{}, err
		}
		unitTypeID = unit.UnitTypeID
		if unit.IsArchived() {
			return models.UnitBlock{}, ErrBlockUnitArchived
		}
		if err := lockUnitTypeRow(ctx, prop.ID, unit.UnitTypeID); err != nil {
			return models.UnitBlock{}, err
		}
		if err := validateBlockBed(ctx, prop.ID, unit, input.BedID); err != nil {
			return models.UnitBlock{}, err
		}
		if err := checkBlockClashes(ctx, prop.ID, unit.ID, input.BedID, input.StartsOn, input.EndsOn, 0); err != nil {
			return models.UnitBlock{}, err
		}

		var createdBy *int64
		if actor != nil {
			createdBy = new(actor.ID)
		}

		block := models.UnitBlock{
			PropertyID: prop.ID,
			UnitID:     unit.ID,
			BedID:      input.BedID,
			Reason:     input.Reason,
			StartsOn:   input.StartsOn,
			EndsOn:     input.EndsOn,
			Notes:      core.TrimOptional(input.Notes),
			CreatedBy:  createdBy,
		}
		if err := model.Create(ctx, &block); err != nil {
			return models.UnitBlock{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_block.created", "unit_block", block.ID, map[string]any{
			"unit_id": unit.ID, "starts_on": block.StartsOn.String(), "ends_on": block.EndsOn.String(), "reason": block.Reason,
		})
		return block, err
	})
	if err == nil {
		_ = event.Dispatch(ctx, events.ChannelARIDirty{
			PropertyID: prop.ID, UnitTypeID: unitTypeID, Kind: models.ARIKindAvailability,
			From: block.StartsOn, To: block.EndsOn,
		})
	}
	return block, err
}

func UpdateUnitBlock(ctx context.Context, prop *models.Property, actor *models.User, blockID int64, input UnitBlockInput) (models.UnitBlock, error) {
	var unitTypeID int64
	var oldStart, oldEnd date.Date
	block, err := db.TransactionValue(ctx, func(ctx context.Context) (models.UnitBlock, error) {
		block, err := model.Query[models.UnitBlock]().WhereEq("id", blockID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.UnitBlock{}, err
		}
		if !block.IsOpen() || block.EndsOn.Before(prop.BusinessDate) {
			return models.UnitBlock{}, ErrBlockNotEditable
		}

		unit, err := db.SelectOne[models.Unit](ctx, "select * from units where id = ? and property_id = ? for update", block.UnitID, prop.ID)
		if err != nil {
			return models.UnitBlock{}, err
		}
		unitTypeID = unit.UnitTypeID
		oldStart, oldEnd = block.StartsOn, block.EndsOn
		if err := lockUnitTypeRow(ctx, prop.ID, unit.UnitTypeID); err != nil {
			return models.UnitBlock{}, err
		}

		inProgress := !block.StartsOn.After(prop.BusinessDate)
		if inProgress && input.StartsOn != block.StartsOn {
			return models.UnitBlock{}, ErrBlockStartLocked
		}
		if err := validateBlockFields(prop, input.Reason, input.StartsOn, input.EndsOn, input.Notes, !inProgress); err != nil {
			return models.UnitBlock{}, err
		}
		if err := checkBlockClashes(ctx, prop.ID, block.UnitID, block.BedID, input.StartsOn, input.EndsOn, block.ID); err != nil {
			return models.UnitBlock{}, err
		}

		block.Reason = input.Reason
		block.StartsOn = input.StartsOn
		block.EndsOn = input.EndsOn
		block.Notes = core.TrimOptional(input.Notes)
		if err := model.Save(ctx, &block); err != nil {
			return models.UnitBlock{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_block.updated", "unit_block", block.ID, map[string]any{
			"starts_on": block.StartsOn.String(), "ends_on": block.EndsOn.String(), "reason": block.Reason,
		})
		return block, err
	})
	if err == nil {
		_ = event.Dispatch(ctx, events.ChannelARIDirty{PropertyID: prop.ID, UnitTypeID: unitTypeID, Kind: models.ARIKindAvailability, From: oldStart, To: oldEnd})
		_ = event.Dispatch(ctx, events.ChannelARIDirty{PropertyID: prop.ID, UnitTypeID: unitTypeID, Kind: models.ARIKindAvailability, From: block.StartsOn, To: block.EndsOn})
	}
	return block, err
}

func EndUnitBlock(ctx context.Context, prop *models.Property, actor *models.User, blockID int64, status models.HousekeepingStatus) (models.UnitBlock, error) {
	if status != models.HousekeepingDirty && status != models.HousekeepingClean {
		return models.UnitBlock{}, ErrBlockEndStatusInvalid
	}

	var unitTypeID int64
	block, err := db.TransactionValue(ctx, func(ctx context.Context) (models.UnitBlock, error) {
		block, err := model.Query[models.UnitBlock]().WhereEq("id", blockID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return models.UnitBlock{}, err
		}
		if !block.IsOpen() || block.StartsOn.After(prop.BusinessDate) || block.EndsOn.Before(prop.BusinessDate) {
			return models.UnitBlock{}, ErrBlockCannotEnd
		}
		if u, uErr := model.Find[models.Unit](ctx, block.UnitID); uErr == nil {
			unitTypeID = u.UnitTypeID
		}

		now := date.Now(ctx)
		block.CompletedAt = &now
		if err := model.Save(ctx, &block); err != nil {
			return models.UnitBlock{}, err
		}

		if block.BedID != nil {
			if _, err := db.Exec(ctx, "update beds set housekeeping_status = ?, updated_at = ? where id = ? and unit_id = ?", status, now, *block.BedID, block.UnitID); err != nil {
				return models.UnitBlock{}, err
			}
		} else {
			if _, err := db.Exec(ctx, "update units set housekeeping_status = ?, updated_at = ? where id = ? and property_id = ?", status, now, block.UnitID, prop.ID); err != nil {
				return models.UnitBlock{}, err
			}
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_block.ended", "unit_block", block.ID, map[string]any{"housekeeping_status": status})
		return block, err
	})
	if err == nil && unitTypeID > 0 {
		_ = event.Dispatch(ctx, events.ChannelARIDirty{PropertyID: prop.ID, UnitTypeID: unitTypeID, Kind: models.ARIKindAvailability, From: block.StartsOn, To: block.EndsOn})
	}
	return block, err
}

func CancelUnitBlock(ctx context.Context, prop *models.Property, actor *models.User, blockID int64) error {
	var unitTypeID int64
	var startsOn, endsOn date.Date
	err := db.Transaction(ctx, func(ctx context.Context) error {
		block, err := model.Query[models.UnitBlock]().WhereEq("id", blockID).WhereEq("property_id", prop.ID).First(ctx)
		if err != nil {
			return err
		}
		if !block.IsOpen() || !block.StartsOn.After(prop.BusinessDate) {
			return ErrBlockCannotCancel
		}
		if u, uErr := model.Find[models.Unit](ctx, block.UnitID); uErr == nil {
			unitTypeID = u.UnitTypeID
		}
		startsOn, endsOn = block.StartsOn, block.EndsOn

		if _, err := db.Exec(ctx, "delete from unit_blocks where id = ? and property_id = ?", block.ID, prop.ID); err != nil {
			return err
		}

		return core.LogActivity(ctx, new(prop.ID), actor, "unit_block.cancelled", "unit_block", block.ID, map[string]any{
			"unit_id": block.UnitID, "starts_on": block.StartsOn.String(), "ends_on": block.EndsOn.String(),
		})
	})
	if err == nil && unitTypeID > 0 {
		_ = event.Dispatch(ctx, events.ChannelARIDirty{PropertyID: prop.ID, UnitTypeID: unitTypeID, Kind: models.ARIKindAvailability, From: startsOn, To: endsOn})
	}
	return err
}

func validateBlockFields(prop *models.Property, reason models.UnitBlockReason, startsOn, endsOn date.Date, notes *string, checkPast bool) error {
	if !models.IsValidUnitBlockReason(reason) {
		return ErrBlockReasonInvalid
	}
	if checkPast && startsOn.Before(prop.BusinessDate) {
		return ErrBlockPastStart
	}
	if endsOn.Before(startsOn) || startsOn.DaysUntil(endsOn) >= 365 {
		return ErrBlockInvalidRange
	}
	if reason == models.BlockOther && core.TrimOptional(notes) == nil {
		return ErrBlockNotesRequired
	}

	return nil
}

func validateBlockBed(ctx context.Context, propertyID int64, unit models.Unit, bedID *int64) error {
	if bedID == nil {
		return nil
	}
	ut, err := model.Query[models.UnitType]().WhereEq("id", unit.UnitTypeID).WhereEq("property_id", propertyID).First(ctx)
	if err != nil {
		return err
	}
	if !ut.IsBedType() {
		return ErrBedUnitNotDorm
	}
	bed, err := model.Query[models.Bed]().WhereEq("id", *bedID).WhereEq("unit_id", unit.ID).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) || (err == nil && bed.IsArchived()) {
		return ErrBedNotAvailable
	}
	return err
}

func checkBlockClashes(ctx context.Context, propertyID, unitID int64, bedID *int64, startsOn, endsOn date.Date, ignoreBlockID int64) error {
	overlapsBlock, err := blockOverlapsExisting(ctx, propertyID, unitID, bedID, startsOn, endsOn, ignoreBlockID)
	if err != nil {
		return err
	}
	if overlapsBlock {
		return ErrBlockOverlap
	}
	overlapsStay, err := blockOverlapsStay(ctx, propertyID, unitID, bedID, startsOn, endsOn)
	if err != nil {
		return err
	}
	if overlapsStay {
		return ErrBlockHasStay
	}
	return nil
}

func blockOverlapsExisting(ctx context.Context, propertyID, unitID int64, bedID *int64, startsOn, endsOn date.Date, ignoreBlockID int64) (bool, error) {
	if bedID == nil {
		return db.SelectOne[bool](ctx, `
			select exists(
				select 1 from unit_blocks
				where property_id = ? and unit_id = ? and completed_at is null
				  and id <> ? and starts_on <= ? and ends_on >= ?
			)
		`, propertyID, unitID, ignoreBlockID, endsOn, startsOn)
	}
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from unit_blocks
			where property_id = ? and unit_id = ? and (bed_id is null or bed_id = ?) and completed_at is null
			  and id <> ? and starts_on <= ? and ends_on >= ?
		)
	`, propertyID, unitID, *bedID, ignoreBlockID, endsOn, startsOn)
}

func blockOverlapsStay(ctx context.Context, propertyID, unitID int64, bedID *int64, startsOn, endsOn date.Date) (bool, error) {
	if bedID == nil {
		return db.SelectOne[bool](ctx, `
			select exists(
				select 1 from stay_nights sn
				join stays s on s.id = sn.stay_id
				where s.property_id = ?
				  and (sn.unit_id = ? or sn.bed_id in (select id from beds where unit_id = ?))
				  and sn.date >= ? and sn.date <= ?
				  and s.status in ('confirmed', 'checked_in', 'checked_out')
                union all
                select 1 from stays s where s.property_id = ? and s.unit_id = ? and s.stay_type = 'day_use'
                    and s.arrival_date between ? and ? and s.status in ('confirmed', 'checked_in')
			)
		`, propertyID, unitID, unitID, startsOn, endsOn, propertyID, unitID, startsOn, endsOn)
	}
	return db.SelectOne[bool](ctx, `
		select exists(
			select 1 from stay_nights sn
			join stays s on s.id = sn.stay_id
			where s.property_id = ?
			  and (sn.unit_id = ? or sn.bed_id = ?)
			  and sn.date >= ? and sn.date <= ?
			  and s.status in ('confirmed', 'checked_in', 'checked_out')
                union all
                select 1 from stays s where s.property_id = ? and s.unit_id = ? and s.stay_type = 'day_use'
                    and s.arrival_date between ? and ? and s.status in ('confirmed', 'checked_in')
		)
	`, propertyID, unitID, *bedID, startsOn, endsOn, propertyID, unitID, startsOn, endsOn)
}

// lockUnitTypeRow takes the same lock CreateStay takes, so a block and a booking for the same unit type
// cannot both pass their clash checks at once.
func lockUnitTypeRow(ctx context.Context, propertyID, unitTypeID int64) error {
	_, err := db.Exec(ctx, "select id from unit_types where id = ? and property_id = ? for update", unitTypeID, propertyID)
	return err
}
