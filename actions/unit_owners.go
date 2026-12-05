package actions

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrUnitOwnerNameTaken      = errors.New("a unit owner with this name already exists")
	ErrUnitOwnerArchived       = errors.New("this unit owner is archived")
	ErrUnitOwnerHasActiveShare = errors.New("end their unit ownerships before archiving this unit owner")
	ErrUnitOwnerKindInvalid    = errors.New("owner kind must be individual or company")
	ErrUnitOwnerFieldRequired  = errors.New("please fill in all required details for this owner kind")
	ErrOTACommissionNotOTA     = errors.New("only OTA booking sources can have an OTA commission percent")
	ErrPercentOutOfRange       = errors.New("percent must be between 0.00 and 100.00 with at most 2 decimals")
	ErrRevenueBaseInvalid      = errors.New("revenue base must be before_ota or after_ota")
)

type UnitOwnerInput struct {
	Kind               models.UnitOwnerKind
	Name               string
	IdentityNumber     *string
	Gender             *models.Gender
	Phone              *string
	Email              *string
	Address            *string
	RegistrationNumber *string
	PICName            *string
	PICIdentityNumber  *string
	PICGender          *models.Gender
	PICPhone           *string
	PICEmail           *string
	Notes              *string
	LoginEmail         *string
}

type UnitOwnerSaveResult struct {
	Owner        models.UnitOwner
	LoginOutcome UnitOwnerLoginOutcome
	TempPassword string
}

func CreateUnitOwner(ctx context.Context, prop *models.Property, actor *models.User, input UnitOwnerInput, portalURL, loginURL string) (UnitOwnerSaveResult, error) {
	owner, err := buildValidatedUnitOwner(prop.ID, input)
	if err != nil {
		return UnitOwnerSaveResult{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (UnitOwnerSaveResult, error) {
		taken, err := unitOwnerNameTaken(ctx, prop.ID, owner.Name, 0)
		if err != nil {
			return UnitOwnerSaveResult{}, err
		}
		if taken {
			return UnitOwnerSaveResult{}, ErrUnitOwnerNameTaken
		}
		if err := model.Create(ctx, &owner); err != nil {
			return UnitOwnerSaveResult{}, err
		}

		loginRes, err := setUnitOwnerLoginTx(ctx, prop, actor, &owner, input.LoginEmail, portalURL, loginURL)
		if err != nil {
			return UnitOwnerSaveResult{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_owner.created", "unit_owner", owner.ID, map[string]any{
			"name": owner.Name, "kind": owner.Kind,
		})
		return UnitOwnerSaveResult{
			Owner:        owner,
			LoginOutcome: loginRes.Outcome,
			TempPassword: loginRes.TempPassword,
		}, err
	})
}

func UpdateUnitOwner(ctx context.Context, prop *models.Property, actor *models.User, ownerID int64, input UnitOwnerInput, portalURL, loginURL string) (UnitOwnerSaveResult, error) {
	next, err := buildValidatedUnitOwner(prop.ID, input)
	if err != nil {
		return UnitOwnerSaveResult{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (UnitOwnerSaveResult, error) {
		existing, err := lockUnitOwner(ctx, prop.ID, ownerID)
		if err != nil {
			return UnitOwnerSaveResult{}, err
		}
		if existing.IsArchived() {
			return UnitOwnerSaveResult{}, ErrUnitOwnerArchived
		}
		taken, err := unitOwnerNameTaken(ctx, prop.ID, next.Name, existing.ID)
		if err != nil {
			return UnitOwnerSaveResult{}, err
		}
		if taken {
			return UnitOwnerSaveResult{}, ErrUnitOwnerNameTaken
		}

		applyUnitOwnerFields(&existing, next)
		if err := model.Save(ctx, &existing); err != nil {
			return UnitOwnerSaveResult{}, err
		}

		loginRes, err := setUnitOwnerLoginTx(ctx, prop, actor, &existing, input.LoginEmail, portalURL, loginURL)
		if err != nil {
			return UnitOwnerSaveResult{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_owner.updated", "unit_owner", existing.ID, map[string]any{
			"name": existing.Name, "kind": existing.Kind,
		})
		return UnitOwnerSaveResult{
			Owner:        existing,
			LoginOutcome: loginRes.Outcome,
			TempPassword: loginRes.TempPassword,
		}, err
	})
}

func ArchiveUnitOwner(ctx context.Context, prop *models.Property, actor *models.User, ownerID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		owner, err := lockUnitOwner(ctx, prop.ID, ownerID)
		if err != nil {
			return err
		}
		if owner.IsArchived() {
			return ErrUnitOwnerArchived
		}

		hasActive, err := db.SelectOne[bool](ctx, `
			select exists(
				select 1
				from unit_ownership_shares s
				join unit_ownership_periods p on p.id = s.period_id
				where s.property_id = ? and s.unit_owner_id = ?
				  and (p.ends_on is null or p.ends_on >= ?)
			)
		`, prop.ID, owner.ID, prop.BusinessDate)
		if err != nil {
			return err
		}
		if hasActive {
			return ErrUnitOwnerHasActiveShare
		}

		now := date.Now(ctx)
		owner.ArchivedAt = &now
		if err := model.Save(ctx, &owner); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
			update unit_owner_users
			set status = 'revoked', revoked_at = ?, updated_at = ?
			where unit_owner_id = ? and status in ('pending', 'active')
		`, now, now, owner.ID); err != nil {
			return err
		}

		return core.LogActivity(ctx, new(prop.ID), actor, "unit_owner.archived", "unit_owner", owner.ID, map[string]any{"name": owner.Name})
	})
}

type UnitOwnerConfigInput struct {
	ShowAmounts             bool
	RevenueBase             models.OwnerRevenueBase
	DefaultManagementFeePct numeric.Decimal
}

func UpdateUnitOwnerConfig(ctx context.Context, prop *models.Property, actor *models.User, input UnitOwnerConfigInput) (models.PropertySetting, error) {
	if !models.IsValidOwnerRevenueBase(input.RevenueBase) {
		return models.PropertySetting{}, ErrRevenueBaseInvalid
	}
	if !isValidPercent(input.DefaultManagementFeePct) {
		return models.PropertySetting{}, ErrPercentOutOfRange
	}
	fee := input.DefaultManagementFeePct.Round(2)

	return db.TransactionValue(ctx, func(ctx context.Context) (models.PropertySetting, error) {
		setting, err := core.EnsurePropertySettings(ctx, prop.ID)
		if err != nil {
			return models.PropertySetting{}, err
		}
		_, err = db.Exec(ctx, `
			update property_settings
			set unit_owner_show_amounts = ?, owner_revenue_base = ?, owner_default_management_fee_percent = ?, updated_at = ?
			where id = ?
		`, input.ShowAmounts, input.RevenueBase, fee, date.Now(ctx), setting.ID)
		if err != nil {
			return models.PropertySetting{}, err
		}
		updated, err := model.Find[models.PropertySetting](ctx, setting.ID)
		if err != nil {
			return models.PropertySetting{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_owner.config_updated", "property", prop.ID, map[string]any{
			"show_amounts": input.ShowAmounts, "revenue_base": input.RevenueBase, "default_management_fee_percent": fee.String(),
		})
		return updated, err
	})
}

func UpdateOTACommission(ctx context.Context, prop *models.Property, actor *models.User, sourceID int64, pct numeric.Decimal) (models.BookingSource, error) {
	if !isValidPercent(pct) {
		return models.BookingSource{}, ErrPercentOutOfRange
	}
	rounded := pct.Round(2)

	return db.TransactionValue(ctx, func(ctx context.Context) (models.BookingSource, error) {
		src, err := model.Query[models.BookingSource]().
			WhereEq("id", sourceID).WhereEq("property_id", prop.ID).WhereNull("deleted_at").First(ctx)
		if err != nil {
			return models.BookingSource{}, err
		}
		if src.Type != models.SourceOTA {
			return models.BookingSource{}, ErrOTACommissionNotOTA
		}
		_, err = db.Exec(ctx, "update booking_sources set ota_commission_percent = ?, updated_at = ? where id = ?", rounded, date.Now(ctx), src.ID)
		if err != nil {
			return models.BookingSource{}, err
		}
		updated, err := model.Find[models.BookingSource](ctx, src.ID)
		if err != nil {
			return models.BookingSource{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "owner_statement.ota_commission_set", "booking_source", src.ID, map[string]any{
			"name": src.Name, "ota_commission_percent": rounded.String(),
		})
		return updated, err
	})
}

func buildValidatedUnitOwner(propertyID int64, input UnitOwnerInput) (models.UnitOwner, error) {
	if !models.IsValidUnitOwnerKind(input.Kind) {
		return models.UnitOwner{}, ErrUnitOwnerKindInvalid
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return models.UnitOwner{}, ErrUnitOwnerFieldRequired
	}
	owner := models.UnitOwner{
		PropertyID: propertyID,
		Kind:       input.Kind,
		Name:       name,
		Phone:      core.TrimOptional(input.Phone),
		Email:      core.TrimOptional(input.Email),
		Address:    core.TrimOptional(input.Address),
		Notes:      core.TrimOptional(input.Notes),
	}
	if input.Kind == models.OwnerKindIndividual {
		owner.IdentityNumber = core.TrimOptional(input.IdentityNumber)
		owner.Gender = normalizeGenderOpt(input.Gender)
	} else {
		owner.RegistrationNumber = core.TrimOptional(input.RegistrationNumber)
		owner.PICName = core.TrimOptional(input.PICName)
		owner.PICIdentityNumber = core.TrimOptional(input.PICIdentityNumber)
		owner.PICGender = normalizeGenderOpt(input.PICGender)
		owner.PICPhone = core.TrimOptional(input.PICPhone)
		owner.PICEmail = core.TrimOptional(input.PICEmail)
	}
	return owner, nil
}

func applyUnitOwnerFields(dst *models.UnitOwner, src models.UnitOwner) {
	dst.Kind = src.Kind
	dst.Name = src.Name
	dst.IdentityNumber = src.IdentityNumber
	dst.Gender = src.Gender
	dst.Phone = src.Phone
	dst.Email = src.Email
	dst.Address = src.Address
	dst.RegistrationNumber = src.RegistrationNumber
	dst.PICName = src.PICName
	dst.PICIdentityNumber = src.PICIdentityNumber
	dst.PICGender = src.PICGender
	dst.PICPhone = src.PICPhone
	dst.PICEmail = src.PICEmail
	dst.Notes = src.Notes
}

func lockUnitOwner(ctx context.Context, propertyID, ownerID int64) (models.UnitOwner, error) {
	return db.SelectOne[models.UnitOwner](ctx, "select * from unit_owners where id = ? and property_id = ? for update", ownerID, propertyID)
}

func unitOwnerNameTaken(ctx context.Context, propertyID int64, name string, ignoreID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `
		select exists(select 1 from unit_owners where property_id = ? and archived_at is null and lower(name) = lower(?) and id <> ?)
	`, propertyID, name, ignoreID)
}

func normalizeGenderOpt(g *models.Gender) *models.Gender {
	if g == nil || !models.IsValidGender(*g) {
		return nil
	}
	v := *g
	return &v
}

func isValidPercent(d numeric.Decimal) bool {
	return d.Sign() >= 0 && d.Cmp(numeric.FromInt(100)) <= 0 && d.Equal(d.Round(2))
}
